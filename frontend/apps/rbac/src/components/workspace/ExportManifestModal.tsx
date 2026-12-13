import { Button, CodeSnippet, InlineLoading, InlineNotification, Modal, Tag } from "@carbon/react";
import { Download } from "@carbon/react/icons";

import { useExportRbacSystemManifestQuery } from "../../api";
import type { RbacSystem } from "../../types";
import { getApiErrorMessage } from "./workspace-helpers";

type ExportManifestModalProps = {
  system: RbacSystem | null;
  onClose: () => void;
};

function download(fileName: string, document: string) {
  const url = URL.createObjectURL(new Blob([document], { type: "application/yaml" }));
  const link = window.document.createElement("a");
  link.href = url;
  link.download = fileName;
  link.click();
  URL.revokeObjectURL(url);
}

/** Shows an application as a manifest, to keep in its repository or import elsewhere. */
export function ExportManifestModal({ system, onClose }: ExportManifestModalProps) {
  const { currentData, error, isFetching } = useExportRbacSystemManifestQuery(
    system?.clientId ?? "",
    { skip: !system, refetchOnMountOrArgChange: true },
  );
  const exported = system ? currentData : undefined;

  return (
    <Modal
      open={Boolean(system)}
      passiveModal
      size="lg"
      modalHeading={system ? `Manifest for ${system.displayName}` : ""}
      onRequestClose={onClose}
    >
      {isFetching && <InlineLoading description="Writing the manifest..." />}
      {error && !isFetching && (
        <InlineNotification
          kind="error"
          lowContrast
          hideCloseButton
          title="Not exported"
          subtitle={getApiErrorMessage(error, "The manifest could not be written.")}
        />
      )}
      {exported && !isFetching && (
        <div className="rbac-confirm">
          <p>
            {exported.fromImport
              ? "Written from the registry and the manifest this application was imported from."
              : "Written from the registry. This application was not imported from a manifest, so check the draft before you use it."}{" "}
            Import it with Import manifest on the Systems page, here or on another deployment.
          </p>
          <div>
            <Tag type={exported.valid ? "green" : "warm-gray"}>
              {exported.valid ? "Imports as it is" : "Needs changes before import"}
            </Tag>
          </div>
          {exported.warnings.length > 0 && (
            <ul className="rbac-confirm__list" aria-label="Before you import it">
              {exported.warnings.map((warning) => (
                <li key={warning}>{warning}</li>
              ))}
            </ul>
          )}
          <CodeSnippet type="multi" feedback="Copied" wrapText aria-label="Manifest">
            {exported.document}
          </CodeSnippet>
          <div>
            <Button
              size="md"
              kind="primary"
              renderIcon={Download}
              onClick={() => download(exported.fileName, exported.document)}
            >
              Download {exported.fileName}
            </Button>
          </div>
        </div>
      )}
    </Modal>
  );
}
