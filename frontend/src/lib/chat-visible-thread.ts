let visibleThreadId: string | null = null;

export function setVisibleChatThread(threadId: string | null) {
  visibleThreadId = threadId;
}

export function getVisibleChatThread() {
  return visibleThreadId;
}