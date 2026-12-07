package org.cao.backend.policy;

import java.io.IOException;

/** Read-only port supplied by a trusted runtime, independent of the dispatch request. */
@FunctionalInterface
public interface WorkflowPolicySource {
    /** Read one exact commit and path; return null for a missing file. Never resolve a moving ref. */
    Document readAtCommit(String repository, String commitSha, String path)
            throws IOException, InterruptedException;

    /** The actual source coordinates, not merely the requested coordinates. */
    record Document(String repository, String commitSha, String path, byte[] bytes) {
        public Document {
            bytes = bytes == null ? null : bytes.clone();
        }

        @Override
        public byte[] bytes() {
            return bytes == null ? null : bytes.clone();
        }
    }
}
