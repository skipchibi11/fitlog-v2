FROM node:24-alpine AS dev
WORKDIR /app
RUN chown node:node /app
USER node
COPY --chown=node:node package.json package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY --chown=node:node . .
EXPOSE 5173
CMD ["npm", "run", "dev"]

# 本番配信用のイメージは、配信方式を決めるPhaseで追加する
FROM dev AS test
RUN npm run lint && npm run typecheck && npm test && npm run build
