FROM node:22-alpine

WORKDIR /app

# Expose the default Astro port
EXPOSE 4321

# Start the Astro development server on 0.0.0.0 so it is accessible from the host
CMD npm install && npm run dev -- --host 0.0.0.0
