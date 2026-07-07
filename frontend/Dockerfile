# nginx:alpine already serves static files out of the box — we just need
# to replace its default welcome page with ours. No build stage needed,
# there's nothing to compile for plain HTML/JS.
FROM nginx:alpine
COPY index.html /usr/share/nginx/html/index.html
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost/ || exit 1
  
EXPOSE 80