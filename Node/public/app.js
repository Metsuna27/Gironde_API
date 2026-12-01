const loginForm = document.getElementById("loginForm");
const registerForm = document.getElementById("registerForm");
const message = document.getElementById("message");

function showForm(type) {

    loginForm.hidden = type !== "login";
    registerForm.hidden = type !== "register";

    message.textContent = "";
}

async function sendRequest(endpoint, data) {

    try {

        const response = await fetch(
            `/api/auth/${endpoint}`,
            {
                method: "POST",
                headers: {
                    "Content-Type": "application/json"
                },
                body: JSON.stringify(data)
            }
        );

        const result = await response.json();

        message.textContent = result.message;

        message.style.color = result.success
            ? "#4ade80"
            : "#f87171";

        return result;

    } catch (error) {

        message.textContent = "Impossible de joindre le serveur";
        message.style.color = "#f87171";

        return null;
    }
}

registerForm.addEventListener("submit", async (event) => {

    event.preventDefault();

    const data = Object.fromEntries(
        new FormData(registerForm)
    );

    const result = await sendRequest("register", data);

    if (result?.success) {
        registerForm.reset();
        showForm("login");

        message.textContent =
            "Compte créé ! Vous pouvez vous connecter.";
    }
});

loginForm.addEventListener("submit", async (event) => {

    event.preventDefault();

    const data = Object.fromEntries(
        new FormData(loginForm)
    );

    const result = await sendRequest("login", data);

    if (result?.success) {
        loginForm.reset();
    }
});

// Gestion de l'affichage des annonces immobilières
const voirAnnonces = document.getElementById("voirAnnonces");
const listeAnnonces = document.getElementById("listeAnnonces");

voirAnnonces.addEventListener("click", async () => {
    listeAnnonces.textContent = "Chargement des annonces...";

    try {
        const response = await fetch(
            "/api/annonces?page=1&limit=5"
        );

        if (!response.ok) {
            throw new Error("Erreur lors de la récupération");
        }

        const annonces = await response.json();

        listeAnnonces.replaceChildren();

        if (annonces.length === 0) {
            listeAnnonces.textContent = "Aucune annonce disponible";
            return;
        }

        annonces.forEach(annonce => {
            const article = document.createElement("article");
            const titre = document.createElement("h3");
            const details = document.createElement("p");

            titre.textContent = annonce.titre;

            details.textContent =
                `${annonce.ville} | ${annonce.surface} m² | ` +
                `${annonce.prix.toLocaleString("fr-FR")} €`;

            article.append(titre, details);
            listeAnnonces.appendChild(article);
        });

    } catch (error) {
        console.error(error);
        listeAnnonces.textContent =
            "Impossible de charger les annonces";
    }
});
