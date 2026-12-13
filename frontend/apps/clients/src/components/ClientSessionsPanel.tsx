import { useState } from "react";
import { createPortal } from "react-dom";
import {
  Button,
  InlineLoading,
  InlineNotification,
  Modal,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
  Tag,
} from "@carbon/react";
import { formatDateTime, useToast } from "@moh-sso/framework";
import type { Client } from "@moh-sso/framework";

import { useEndClientSessionsMutation, useListClientSessionsQuery } from "../api";
import "./client-components.scss";

type ClientSessionsPanelProps = {
  client: Client;
  /** Signing everyone out needs clients:write. */
  canWrite: boolean;
};

function errorMessage(error: unknown, fallback: string): string {
  const data = (error as { data?: { error?: { message?: string }; message?: string } })?.data;
  return data?.error?.message || data?.message || fallback;
}

/** Who is signed in through a client, with signing them all out. */
export function ClientSessionsPanel({ client, canWrite }: ClientSessionsPanelProps) {
  const toast = useToast();
  const { data: sessions = [], isLoading, error, refetch } = useListClientSessionsQuery(client.id);
  const [endAll, { isLoading: ending }] = useEndClientSessionsMutation();
  const [confirming, setConfirming] = useState(false);
  const [failure, setFailure] = useState<string | null>(null);

  const handleEndAll = async () => {
    try {
      setFailure(null);
      const result = await endAll(client.id).unwrap();
      setConfirming(false);
      if (result.failed > 0) {
        setFailure(
          `${result.ended} sessions ended; ${result.failed} could not be ended. Try again to end the rest.`,
        );
      } else {
        toast.success({
          title: "Sessions ended",
          subtitle: `${result.ended} sessions that used ${client.clientId} were ended.`,
        });
      }
    } catch (err) {
      setConfirming(false);
      setFailure(errorMessage(err, "The sessions could not be ended."));
    }
  };

  return (
    <div className="client-sessions">
      <p>
        People signed in to <strong>{client.clientId}</strong> right now, at most 1000. A session
        covers every application that browser signed in to.
      </p>
      {failure && (
        <InlineNotification
          kind="error"
          lowContrast
          title="Not all signed out"
          subtitle={failure}
          onCloseButtonClick={() => setFailure(null)}
        />
      )}
      {isLoading ? (
        <InlineLoading description="Loading sessions…" />
      ) : error ? (
        <>
          <InlineNotification
            kind="error"
            lowContrast
            hideCloseButton
            title="Sessions unavailable"
            subtitle={errorMessage(error, "The sessions could not be loaded.")}
          />
          <Button size="sm" kind="ghost" onClick={() => void refetch()}>
            Retry
          </Button>
        </>
      ) : sessions.length === 0 ? (
        <p className="client-sessions__empty">Nobody is signed in to {client.clientId}.</p>
      ) : (
        <>
          <Table size="sm" aria-label={`Sessions using ${client.clientId}`}>
            <TableHead>
              <TableRow>
                <TableHeader>User</TableHeader>
                <TableHeader>IP address</TableHeader>
                <TableHeader>Last active</TableHeader>
                <TableHeader>Applications</TableHeader>
              </TableRow>
            </TableHead>
            <TableBody>
              {sessions.map((session) => (
                <TableRow key={session.id}>
                  <TableCell>{session.username || session.userId}</TableCell>
                  <TableCell>{session.ipAddress || "—"}</TableCell>
                  <TableCell>{formatDateTime(session.lastAccess)}</TableCell>
                  <TableCell>
                    {session.clients.map((name) => (
                      <Tag key={name} size="sm" type="cool-gray">
                        {name}
                      </Tag>
                    ))}
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
          {canWrite && (
            <Button
              kind="danger--tertiary"
              size="md"
              disabled={ending}
              onClick={() => setConfirming(true)}
            >
              Sign everyone out
            </Button>
          )}
        </>
      )}
      {/* The panel is a positioning container: render the dialog over the page. */}
      {createPortal(
        <Modal
          open={confirming}
          danger
          size="sm"
          modalHeading={`Sign everyone out of ${client.clientId}?`}
          primaryButtonText={ending ? "Signing out…" : "Sign everyone out"}
          secondaryButtonText="Cancel"
          primaryButtonDisabled={ending}
          onRequestClose={() => setConfirming(false)}
          onRequestSubmit={() => void handleEndAll()}
        >
          <p>
            All {sessions.length} sessions end. Those people are signed out of every application
            they opened in that browser, not only {client.clientId}, and can sign in again straight
            away. To stop new sign-ins, disable the client.
          </p>
        </Modal>,
        document.body,
      )}
    </div>
  );
}
