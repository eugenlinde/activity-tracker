package dev.eugenlinde.activitytracker.authentication.service;

import dev.eugenlinde.activitytracker.authentication.dto.LoginRequest;
import org.springframework.security.authentication.AuthenticationManager;
import org.springframework.security.authentication.UsernamePasswordAuthenticationToken;
import org.springframework.security.core.Authentication;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

@Service
@Transactional
public class AuthenticationService {
    private final AuthenticationManager authenticationManager;
    private final TokenService tokenService;

    public AuthenticationService(
            AuthenticationManager authenticationManager,
            TokenService tokenService
    ) {
        this.authenticationManager = authenticationManager;
        this.tokenService = tokenService;
    }

    public String logIn(LoginRequest loginRequest) {
        UsernamePasswordAuthenticationToken authenticationToken =
                UsernamePasswordAuthenticationToken
                        .unauthenticated(
                                loginRequest.email(),
                                loginRequest.password()
                        );

        Authentication authentication = authenticationManager.authenticate(authenticationToken);

        return tokenService.generateToken(authentication);
    }
}
