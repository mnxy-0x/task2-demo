# nginx:alpine already serves static files out of the box — we just need
# to replace its default welcome page with ours. No build stage needed,
# there's nothing to compile for plain HTML/JS.
FROM nginx:alpine
COPY index.html /usr/share/nginx/html/index.html
EXPOSE 80