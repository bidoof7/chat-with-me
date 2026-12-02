const chatSocket = new WebSocket("ws://localhost:8080/ws");
const chatForm = document.getElementById("chat-form");
const messageInput = document.getElementById("message-input");
const messages = document.getElementById("my-chat");

// Connection established
chatSocket.onopen = () => {
  socket.send("Hello from client");
};

// Receive message
chatSocket.onmessage = (event) => {
  // Display message
  const message = JSON.parse(event.data);

  switch (message.type) {
    case "connected":
      myClientId = message.clientId;

      console.log("My Client ID:", myClientId);
      break;

    case "chat":
      renderMessage(message.clientId, message.content);
      break;
  }
};

// Connection closed
chatSocket.onclose = () => {
  console.log("Disconnected");
};

chatForm.addEventListener("submit", (event) => {
  // Prevent browser from reloading the page
  event.preventDefault();

  // Get input value
  const message = messageInput.value.trim();

  // Validate input
  if (!message) {
    return;
  }

  if (socket.readyState !== WebSocket.OPEN) {
    console.error("WebSocket is not connected");
    return;
  }

  chatSocket.send(message);

  // Clear input
  messageInput.value = "";
  messageInput.focus();
});

function renderMessage(clientId, content) {
  const messageElement = document.createElement("div");

  const isMe = clientId === myClientId;

  messageElement.classList.add(isMe ? "my-message" : "other-message");

  const sender = document.createElement("strong");

  sender.textContent = isMe ? "You" : `Client ${clientId.slice(0, 8)}`;

  const messageContent = document.createElement("p");
  messageContent.textContent = content;

  messageElement.append(sender, messageContent);

  messages.appendChild(messageElement);
}
