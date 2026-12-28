# Escolhas
Authorization Code com PKCE S256, cookie temporário HttpOnly, estado e nonce. Retorno pelo fragmento para evitar colocar o código no log de acesso. Conferir assinatura, emissor, destinatário, validade e e-mail verificado. O vínculo usa exclusivamente emissor e sujeito. Credenciais do provedor permanecem fora do portal. Google será um provedor federado no Keycloak.
