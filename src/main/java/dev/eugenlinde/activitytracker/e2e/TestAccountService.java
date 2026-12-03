package dev.eugenlinde.activitytracker.e2e;

import dev.eugenlinde.activitytracker.user.UserRepository;
import dev.eugenlinde.activitytracker.user.model.Role;
import dev.eugenlinde.activitytracker.user.model.User;
import lombok.extern.slf4j.Slf4j;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.boot.context.event.ApplicationReadyEvent;
import org.springframework.context.event.EventListener;
import org.springframework.security.crypto.password.PasswordEncoder;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

@Slf4j
@Service
public class TestAccountService {
    public static final String TEST_EMAIL = "e2e@e2e.invalid";
    public static final int MIN_PASSWORD_LENGTH = 24;

    private final UserRepository userRepository;
    private final PasswordEncoder passwordEncoder;
    private final String password;

    public TestAccountService(
            UserRepository userRepository,
            PasswordEncoder passwordEncoder,
            @Value("${e2e.password:}") String password) {
        this.userRepository = userRepository;
        this.passwordEncoder = passwordEncoder;
        this.password = password;
    }

    @EventListener(ApplicationReadyEvent.class)
    @Transactional
    public void ensure() {
        if (password.isBlank()) {
            return;
        }
        if (password.length() < MIN_PASSWORD_LENGTH) {
            log.error("e2e.password is shorter than {} characters; no test account", MIN_PASSWORD_LENGTH);
            return;
        }

        User user = userRepository.findByEmail(TEST_EMAIL).orElseGet(User::new);
        user.setEmail(TEST_EMAIL);
        user.setRole(Role.USER);
        user.setFirstName("E2E");
        user.setLastName("");
        user.setEnabled(true);
        user.setPassword(passwordEncoder.encode(password));
        userRepository.save(user);
        log.warn("The test account {} can sign in; this must never be a production or staging server", TEST_EMAIL);
    }
}
