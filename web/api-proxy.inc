limit_req zone=access burst=30 nodelay;
limit_req_status 429;
if ($http_sec_fetch_site ~ "^(cross-site|same-site)$") { return 403; }
if ($args != "") { return 400; }
proxy_pass_request_headers off;
proxy_set_header Cookie $http_cookie;
proxy_set_header Content-Type application/json;
proxy_pass http://bff:9092;
