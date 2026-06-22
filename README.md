# InboxTrigger-GO

`InboxTrigger-GO` is a lightweight, self-hosted, event-driven processing pipeline written in Go. It securely polls your Gmail inbox for specific unread emails and orchestrates automated, multi-step sequential workflows (such as executing local bash scripts, downloading attachments, or triggering alerts) based on customizable routing rules.

---

## System Architecture

The application functions as a decoupled data pipeline divided into five core stages, maximizing isolation and fault tolerance:

1. **Gmail Poller:** Periodically queries the Gmail API for unread messages matching specific criteria.
2. **Feature Extractor:** Fetches the full cryptographic payload, headers, body, and attachments, mapping them into a unified internal data structure.
3. **Rules Router:** Evaluates email metadata (Sender, Subject, Keywords) against user-defined triggers.
4. **Step Runner:** Sequentially executes a pipeline array of individual worker tasks.
5. **State Updater:** Marks the source email as `READ` in your inbox *only* if all pipeline steps complete successfully.

```mermaid
graph TD
    A[1. Gmail Poller] -->|Array of Message IDs| B[2. Feature Extractor]
    B -->|Populated EmailJob Struct| C[3. Rules Router]
    C -->|If Matched| D[4. Step Runner]
    D -->|If All Steps Succeed| E[5. State Updater]
```



