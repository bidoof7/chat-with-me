const API_URL = "http://localhost:8080";

const authScreen = document.getElementById("auth-screen");
const chatApp = document.getElementById("chat-app");

const googleLoginButton = document.getElementById("google-login");
// const logoutButton = document.getElementById("logout");

function showLogin() {
    authScreen.classList.remove("hidden");
    chatApp.classList.add("hidden");
}

function showChat(user) {
    authScreen.classList.add("hidden");
    chatApp.classList.remove("hidden");

    document.getElementById("user-info").textContent =
        `${user.name}`;
}

async function checkAuth() {
    showLogin();

    try {
        const response = await fetch(`http://localhost:8080/api/me`, {
            method: "GET",
            credentials: "include",
        });

        if (!response.ok) {
            showLogin();
            return;
        }

        const user = await response.json();

        showChat(user);
        await initializeChat(user);
    } catch (error) {
        console.error("Authentication check failed:", error);
        showLogin();
    }
}

googleLoginButton.addEventListener("click", () => {
    window.location.href = `http://localhost:8080/auth/google/login`;
});

// logoutButton.addEventListener("click", async () => {
//     await fetch(`http://localhost:8080/auth/logout`, {
//         method: "POST",
//         credentials: "include",
//     });
//
//     location.reload();
// });
document.addEventListener("DOMContentLoaded", checkAuth);
