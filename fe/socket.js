const API_URL = "https://chat-with-me-ilel.onrender.com";
const chatForm = document.getElementById("chat-form");
const messageInput = document.getElementById("message-input");
const messages = document.getElementById("my-chat");

let myClientId = null;
let myUserId = null;
let chatSocket = null;

// Create WebSocket connection
function connectWebSocket() {
    // Avoid creating duplicate connections
    if (
        chatSocket &&
        (
            chatSocket.readyState === WebSocket.OPEN ||
            chatSocket.readyState === WebSocket.CONNECTING
        )
    ) {
        return;
    }

    const WS_URL = API_URL.replace(/^http/, "ws");

    chatSocket = new WebSocket(`${WS_URL}/ws`);

    // Connection established
    chatSocket.onopen = () => {
        console.log("Connected to chat server");
    };

    // Receive message
    chatSocket.onmessage = (event) => {
        const message = JSON.parse(event.data);

        switch (message.type) {
            case "connected":
                myClientId = message.clientId;
                break;

            case "chat":
                renderMessage(message);
                break;
        }
    };

    // Connection closed
    chatSocket.onclose = (event) => {
        console.log("WebSocket closed:", {
            code: event.code,
            reason: event.reason,
            wasClean: event.wasClean
        });

        myClientId = null;
    };

    // Connection error
    chatSocket.onerror = (error) => {
        console.error("WebSocket error:", error);
    };
}

// Send message
chatForm.addEventListener("submit", (event) => {
    event.preventDefault();

    const content = messageInput.value.trim();

    if (!content) {
        return;
    }

    if (!chatSocket || chatSocket.readyState !== WebSocket.OPEN) {
        console.error("WebSocket is not connected");
        return;
    }

    chatSocket.send(content);

    messageInput.value = "";
    messageInput.focus();

    scrollToBottom();
});

// Initialize chat after authentication
async function initializeChat(user) {
    myUserId = user.id;

    await loadMessages();

    connectWebSocket();
}

// Render message
function renderMessage(message) {
    const messageElement = document.createElement("div");

    const isMe = message.userId === myUserId;

    messageElement.classList.add(
        "message",
        isMe ? "my-message" : "other-message"
    );

    const sender = document.createElement("strong");

    sender.textContent = isMe
        ? "You"
        : `UserID ${(message.userId || "").slice(0, 6)}`;

    const messageContent = document.createElement("p");
    messageContent.textContent = message.content;

    messageElement.append(sender, messageContent);

    messages.appendChild(messageElement);
}

async function loadMessages() {
    try {
        const response = await fetch(
            `${API_URL}/api/messages`,
            {
                credentials: "include"
            }
        );

        if (!response.ok) {
            throw new Error("Failed to load messages");
        }

        const history = await response.json();

        messages.innerHTML = "";

        history.forEach(message => {
            renderMessage(message);
        });

        scrollToBottom()
    } catch (error) {
        console.error("Load messages failed:", error);
    }
}

function scrollToBottom() {
  requestAnimationFrame(() => {
    messages.scrollTop = messages.scrollHeight;
  });
}
