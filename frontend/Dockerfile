# Stage 1: Build the frontend application
FROM node:20-alpine AS builder

WORKDIR /app

# Copy frontend package files and install dependencies
COPY frontend/package.json frontend/package-lock.json ./frontend/
WORKDIR /app/frontend
RUN npm install

# Copy frontend source code
COPY frontend/. .

# Copy blockchain directory
WORKDIR /app
COPY blockchain ./blockchain

# Install blockchain dependencies and compile contracts
WORKDIR /app/blockchain
COPY blockchain/package.json ./package.json
RUN npm install
RUN npx hardhat compile
RUN ls -R /app/blockchain

# Return to frontend directory for build
WORKDIR /app/frontend

RUN npm run build

# Stage 2: Serve the application with Nginx
FROM nginx:alpine

COPY --from=builder /app/frontend/dist /usr/share/nginx/html

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]
