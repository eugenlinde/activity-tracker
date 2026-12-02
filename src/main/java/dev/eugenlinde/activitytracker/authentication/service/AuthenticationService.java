package dev.eugenlinde.activitytracker.authentication.service;

import dev.eugenlinde.activitytracker.authentication.dto.LoginRequest;
import dev.eugenlinde.activitytracker.authentication.dto.LoginResponse;
import dev.eugenlinde.activitytracker.common.exception.DemoNotAvailableException;
import dev.eugenlinde.activitytracker.demo.service.DemoDataService;
import dev.eugenlinde.activitytracker.user.UserRepository;
import dev.eugenlinde.activitytracker.user.model.Role;
import dev.eugenlinde.activitytracker.user.model.SecurityUser;
import dev.eugenlinde.activitytracker.user.model.User;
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

    private final UserRepository userRepository;

    public AuthenticationService(
            AuthenticationManager authenticationManager,
            TokenService tokenService,
            UserRepository userRepository
    ) {
        this.authenticationManager = authenticationManager;
        this.tokenService = tokenService;
        this.userRepository = userRepository;
    }

    public LoginResponse demoLogIn() {
        User demo = userRepository.findByEmail(DemoDataService.DEMO_EMAIL)
                .filter(user -> user.getRole() == Role.DEMO && user.isEnabled())
                .orElseThrow(DemoNotAvailableException::new);

        return new LoginResponse(tokenService.generateDemoToken(new SecurityUser(demo)), demo.getRole());
    }

    public LoginResponse logIn(LoginRequest loginRequest) {
        UsernamePasswordAuthenticationToken authenticationToken =
                UsernamePasswordAuthenticationToken
                        .unauthenticated(
                                loginRequest.email(),
                                loginRequest.password()
                        );

        Authentication authentication = authenticationManager.authenticate(authenticationToken);

        SecurityUser principal = (SecurityUser) authentication.getPrincipal();

        return new LoginResponse(tokenService.generateToken(authentication), principal.getRole());
    }
}
