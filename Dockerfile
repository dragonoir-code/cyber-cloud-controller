# --- ÉTAPE 1 : Compilation du code Go ---
FROM golang:1.26-alpine AS builder

# On définit le dossier de travail dans le conteneur
WORKDIR /app

# On copie les fichiers de dépendances d'abord (optimisation du cache Docker)
COPY go.mod ./
RUN go mod download

# On copie tout le reste du code source
COPY . .

# On compile le binaire Go de manière statique (autonome) pour l'architecture Linux
RUN CGO_ENABLED=0 GOOS=linux go build -o cyber-controller ./cmd/controller/main.go

# --- ÉTAPE 2 : Image finale sécurisée ---
FROM alpine:3.19

WORKDIR /root/

# On copie le binaire autonome depuis l'étape 1
COPY --from=builder /app/cyber-controller .

# On copie aussi nos certificats de sécurité générés
COPY --from=builder /app/certs ./certs

# On indique le port que le conteneur doit ouvrir
EXPOSE 8443

# Commande de démarrage
CMD ["./cyber-controller"]