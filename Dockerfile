FROM nginx:1.27-alpine

# Replace default Nginx config with SAKplayer COOP/COEP config
RUN rm -f /etc/nginx/conf.d/default.conf
COPY nginx.conf /etc/nginx/conf.d/default.conf

# Copy single-file application and prepare mount points
COPY index.html /usr/share/nginx/html/index.html
COPY plugins/ /usr/share/nginx/html/plugins/
RUN mkdir -p /usr/share/nginx/html/music

EXPOSE 80

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -qO- http://127.0.0.1/ >/dev/null || exit 1
