const express = require("express");
const path = require("path");

const authRoutes = require("./routes/authRoutes");

const app = express();
const PORT = 3000;

app.use(express.json({ limit: "16kb" }));

app.use(express.static(
    path.join(__dirname, "public")
));

app.use("/api/auth", authRoutes);

// Route pour récupérer les annonces avec pagination et filtres
app.get("/api/annonces", async (req, res) => {

    const params = new URLSearchParams();

    const filtres = [
        "page",
        "limit",
        "ville",
        "prix_max",
        "surface_min"
    ];

    for (const filtre of filtres) {
        if (typeof req.query[filtre] === "string") {
            params.set(filtre, req.query[filtre]);
        }
    }

    try {
        const response = await fetch(
            `http://127.0.0.1:8080/api/annonces?${params.toString()}`
        );

        const annonces = await response.json();

        res.status(response.status).json(annonces);

    } catch (error) {
        console.error("Erreur API Go :", error);

        res.status(502).json({
            success: false,
            message: "API Go indisponible"
        });
    }
});


app.listen(PORT, "127.0.0.1", () => {
    console.log(
        `Serveur Node.js : http://127.0.0.1:${PORT}`
    );
});