#!/usr/bin/env python3
"""Exercise the reference seed against an isolated PostgreSQL container."""
import importlib.util
from pathlib import Path
import subprocess
import time
import unittest
import uuid

spec = importlib.util.spec_from_file_location('seed', Path(__file__).with_name('seed-health-context.py'))
seed = importlib.util.module_from_spec(spec)
spec.loader.exec_module(seed)


class HealthContextSeedTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.container = 'health-context-seed-test-' + uuid.uuid4().hex[:10]
        subprocess.run(['docker', 'run', '-d', '--rm', '--name', cls.container,
                        '-e', 'POSTGRES_PASSWORD=fixture-only', 'postgres:16-alpine'],
                       check=True, stdout=subprocess.DEVNULL)
        cls.addClassCleanup(subprocess.run, ['docker', 'rm', '-f', cls.container],
                            check=True, stdout=subprocess.DEVNULL)
        for _ in range(60):
            ready = subprocess.run(['docker', 'exec', cls.container, 'pg_isready', '-U', 'postgres'],
                                   stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
            if ready.returncode == 0:
                break
            time.sleep(1)
        else:
            raise RuntimeError('PostgreSQL did not become ready')

    @classmethod
    def sql(cls, sql, check=True):
        result = subprocess.run(['docker', 'exec', '-i', cls.container, 'psql', '-X', '-qAt',
                               '-v', 'ON_ERROR_STOP=1', '-U', 'postgres'],
                              input=sql, text=True, capture_output=True)
        if check and result.returncode:
            raise AssertionError(result.stderr)
        return result.stdout.strip()

    def test_reference_hierarchy_is_repeatable_and_preserves_existing_access(self):
        # A database without the required migrations must fail before mutation.
        result = subprocess.run(['docker', 'exec', '-i', self.container, 'psql', '-X',
                                 '-v', 'ON_ERROR_STOP=1', '-U', 'postgres'],
                                input=seed.seed_sql(), text=True, capture_output=True)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('Apply primary database migrations through version 60', result.stderr)
        self.assertEqual(self.sql("SELECT to_regclass('health_context_nodes') IS NULL;"), 't')
        migrations = seed.REFERENCE.parent
        self.sql('CREATE TABLE ihp_rbac_groups(id uuid PRIMARY KEY);')
        for filename in ('000054_add_health_contexts.up.sql', '000056_bridge_surveillance_health_contexts.up.sql'):
            self.sql((migrations / filename).read_text())
        # Install the real schema and triggers with an empty geography registry.
        self.sql(seed.REFERENCE.read_text().split(seed.MARKER)[0] + 'COMMIT;')
        self.sql(seed.seed_sql())
        counts = self.sql("""SELECT (SELECT count(*) FROM geography.regions),
            (SELECT count(*) FROM geography.districts),
            (SELECT count(*) FROM geography.sub_counties),
            (SELECT count(*) FROM geography.facilities);""")
        self.assertEqual(counts, '17|146|177|6150')
        # Every location has a context and reaches the Uganda national root.
        for table, kind in seed.LEVELS:
            missing = self.sql(f"""SELECT count(*) FROM geography.{table} g
                WHERE NOT EXISTS (SELECT 1 FROM health_context_aliases a
                JOIN health_context_closure c ON c.descendant_id=a.context_node_id
                JOIN health_context_nodes root ON root.id=c.ancestor_id AND root.code='UG'
                WHERE a.namespace='geography-{kind}' AND a.external_id=g.id::text);""")
            self.assertEqual(missing, '0', table)
        self.sql("""UPDATE geography.regions SET name=' ACHOLI ' WHERE name='Acholi';
            UPDATE health_context_nodes SET enabled=false WHERE name=' ACHOLI ';
            INSERT INTO user_health_context_assignments(user_id,context_node_id,scope_mode)
            SELECT 'fixture-user',id,'NODE_ONLY' FROM health_context_nodes
            WHERE name=' ACHOLI ';""")
        before = self.sql("SELECT md5(string_agg(row_to_json(n)::text, '' ORDER BY id)) FROM health_context_nodes n;")
        self.sql(seed.seed_sql())
        after = self.sql("SELECT md5(string_agg(row_to_json(n)::text, '' ORDER BY id)) FROM health_context_nodes n;")
        self.assertEqual(before, after, 'Rerun changed existing context identities or state')
        self.assertEqual(self.sql("SELECT count(*) FROM user_health_context_assignments WHERE user_id='fixture-user' AND scope_mode='NODE_ONLY';"), '1')
        self.assertEqual(self.sql("SELECT count(*) FROM geography.regions;"), '17')
        stable = self.sql("SELECT md5(string_agg(row_to_json(n)::text, '' ORDER BY id)) FROM health_context_nodes n;")
        self.sql(seed.seed_sql())
        self.assertEqual(stable, self.sql("SELECT md5(string_agg(row_to_json(n)::text, '' ORDER BY id)) FROM health_context_nodes n;"))
        # A legacy surveillance alias must be adopted instead of replacing an
        # assigned, disabled context when its canonical alias is absent.
        self.sql("""INSERT INTO health_context_aliases(context_node_id,namespace,external_id)
            SELECT context_node_id,'surveillance-region',external_id
            FROM health_context_aliases a JOIN health_context_nodes n ON n.id=a.context_node_id
            WHERE a.namespace='geography-region' AND n.name=' ACHOLI ';
            DELETE FROM health_context_aliases WHERE namespace='geography-region'
            AND context_node_id IN (SELECT id FROM health_context_nodes WHERE name=' ACHOLI ');""")
        self.sql(seed.seed_sql())
        self.assertEqual(self.sql("""SELECT count(*) FROM user_health_context_assignments u
            JOIN health_context_nodes n ON n.id=u.context_node_id
            JOIN health_context_aliases a ON a.context_node_id=n.id
            WHERE u.user_id='fixture-user' AND NOT n.enabled AND a.namespace='geography-region';"""), '1')


if __name__ == '__main__':
    unittest.main()
