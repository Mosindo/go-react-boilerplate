-- Identifier chosen by the app for each message it sends. When the response to
-- a send is lost, the retry carries the same identifier and gets the stored
-- message back instead of delivering it twice.
ALTER TABLE messages ADD COLUMN client_id TEXT NULL CHECK (char_length(client_id) BETWEEN 1 AND 64);
CREATE UNIQUE INDEX messages_client_id_key ON messages (conversation_id, sender_id, client_id)
  WHERE client_id IS NOT NULL;
