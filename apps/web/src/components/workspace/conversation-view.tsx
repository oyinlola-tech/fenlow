"use client";

import { useEffect, useRef, useState } from "react";
import type { MediaFile } from "@fenlow/api-client";
import { ChatMediaPicker } from "./chat-media-picker";
import { ChatAttachment } from "./chat-attachment";
import { ConversationMute } from "./conversation-mute";
import { MessageReactions } from "./message-reactions";
import { MessageActions } from "./message-actions";
import { useConversation } from "../../lib/use-conversation";
import "../../app/styles/chat.css";

export function ConversationView({
  workspace,
  conversation,
  title,
}: {
  workspace: string;
  conversation: string;
  title: string;
}) {
  const chat = useConversation(workspace, conversation);
  const [body, setBody] = useState("");
  const [files, setFiles] = useState<MediaFile[]>([]);
  const [picker, setPicker] = useState(false);
  const [replyTo, setReplyTo] = useState<string | undefined>();
  const list = useRef<HTMLDivElement>(null);
  const typingTimer = useRef<ReturnType<typeof setTimeout> | null>(null);
  const atBottom = useRef(true);

  useEffect(() => {
    if (atBottom.current && list.current) list.current.scrollTop = list.current.scrollHeight;
  }, [chat.messages, chat.pending]);

  useEffect(
    () => () => {
      if (typingTimer.current) clearTimeout(typingTimer.current);
    },
    [],
  );

  function change(value: string) {
    setBody(value);
    chat.setComposerTyping(Boolean(value.trim()));
    if (typingTimer.current) clearTimeout(typingTimer.current);
    typingTimer.current = setTimeout(() => chat.setComposerTyping(false), 1500);
  }

  return (
    <section className="chat-view">
      <header className="chat-view-header">
        <div>
          <h2>{title}</h2>
          <p role="status">{chat.connection}</p>
        </div>
        <div>
          <span className="chat-security">Server-encrypted</span>
          <ConversationMute
            key={workspace + conversation}
            workspace={workspace}
            conversation={conversation}
          />
        </div>
      </header>
      <div
        className="chat-history"
        ref={list}
        onScroll={(event) => {
          const el = event.currentTarget;
          atBottom.current = el.scrollHeight - el.scrollTop - el.clientHeight < 48;
          chat.setAtBottom(atBottom.current);
        }}
      >
        {!chat.messages.length && <p className="console-muted">No messages yet.</p>}
        {chat.messages.map((message, index) => {
          const date = message.createdAt.toLocaleDateString();
          const previous = index ? chat.messages[index - 1].createdAt.toLocaleDateString() : "";
          const own = message.senderId === chat.ownId;
          const parent = message.replyTo
            ? chat.messages.find((item) => item.id === message.replyTo)
            : undefined;
          const read = Object.entries(chat.receipts).some(
            ([user, sequence]) => user !== chat.ownId && sequence >= message.sequence,
          );
          const delivered = Object.entries(chat.delivered).some(
            ([user, sequence]) => user !== chat.ownId && sequence >= message.sequence,
          );
          return (
            <div key={message.id}>
              {date !== previous && <p className="chat-date">{date}</p>}
              <article className={own ? "chat-bubble is-own" : "chat-bubble"}>
                <small>{own ? "You" : message.senderId}</small>
                {message.replyTo && (
                  <blockquote className="chat-reply-preview">
                    {parent?.body || "Original message unavailable"}
                  </blockquote>
                )}
                <p>{message.body || (!message.attachments?.length ? "Message deleted" : "")}</p>
                {message.attachments?.map((file) => (
                  <ChatAttachment key={file.id} workspace={workspace} file={file} />
                ))}
                {(message.body || !!message.attachments?.length) && (
                  <MessageReactions
                    items={message.reactions ?? []}
                    ownId={chat.ownId}
                    onChange={(kind, add) => chat.react(message.id, kind, add)}
                  />
                )}
                {(message.body || !!message.attachments?.length) && (
                  <button
                    type="button"
                    className="chat-reply-button"
                    onClick={() => setReplyTo(message.id)}
                  >
                    Reply
                  </button>
                )}
                {own && (message.body || !!message.attachments?.length) && (
                  <MessageActions
                    body={message.body}
                    onMutate={(body) => chat.mutate(message.id, body)}
                  />
                )}
                <time>
                  {message.createdAt.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })}
                  {own && ` · ${read ? "Read" : delivered ? "Delivered" : "Sent"}`}
                </time>
              </article>
            </div>
          );
        })}
        {chat.pending.map((item) => (
          <article className="chat-bubble is-own" key={item.clientId}>
            <p>{item.body || "Media attachment"}</p>
            <small>{item.state}</small>
            {item.state === "failed" && (
              <button onClick={() => chat.retry(item.clientId)}>Retry</button>
            )}
          </article>
        ))}
      </div>
      {chat.mutationError && <p role="alert">{chat.mutationError}</p>}
      <p className="chat-typing" role="status">
        {chat.typing ? "Someone is typing…" : "\u00a0"}
      </p>
      <form
        className="chat-composer"
        onSubmit={(event) => {
          event.preventDefault();
          if (!body.trim() && !files.length) return;
          chat.send(
            body.trim(),
            replyTo,
            files.map((file) => file.id),
          );
          setReplyTo(undefined);
          setFiles([]);
          setPicker(false);
          change("");
        }}
      >
        {replyTo && (
          <div className="chat-reply-preview">
            Replying to:{" "}
            {chat.messages.find((item) => item.id === replyTo)?.body || "Message unavailable"}
            <button type="button" onClick={() => setReplyTo(undefined)}>
              Cancel reply
            </button>
          </div>
        )}
        {picker && (
          <ChatMediaPicker
            workspace={workspace}
            selected={files}
            onChange={setFiles}
            onClose={() => setPicker(false)}
          />
        )}
        {!!files.length && (
          <div className="chat-selected-files">
            {files.map((file) => (
              <button
                key={file.id}
                type="button"
                onClick={() => setFiles(files.filter((item) => item.id !== file.id))}
              >
                {file.filename} ×
              </button>
            ))}
          </div>
        )}
        <button type="button" className="console-button" onClick={() => setPicker(!picker)}>
          Attach media
        </button>
        <textarea
          aria-label="Message"
          placeholder="Write a message…"
          maxLength={4000}
          value={body}
          onChange={(event) => change(event.target.value)}
        />
        <button className="console-button" disabled={!body.trim() && !files.length}>
          Send
        </button>
      </form>
    </section>
  );
}
