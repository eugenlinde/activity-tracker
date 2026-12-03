package dev.eugenlinde.activitytracker.user.service;

import dev.eugenlinde.activitytracker.user.EmailAddress;
import dev.eugenlinde.activitytracker.user.UserRepository;
import dev.eugenlinde.activitytracker.user.model.Role;
import dev.eugenlinde.activitytracker.user.model.User;
import org.springframework.security.crypto.password.PasswordEncoder;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.security.SecureRandom;

@Service
@Transactional
public class ViewerAccountService {
    private static final String ALPHABET = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789";
    private static final int PASSWORD_LENGTH = 20;

    private final UserRepository userRepository;
    private final PasswordEncoder passwordEncoder;
    private final SecureRandom random = new SecureRandom();

    public ViewerAccountService(UserRepository userRepository, PasswordEncoder passwordEncoder) {
        this.userRepository = userRepository;
        this.passwordEncoder = passwordEncoder;
    }

    public record CreatedViewer(User user, String password) {
    }

    public CreatedViewer createViewer(String email, String name) {
        String rawPassword = generatePassword();
        User viewer = new User();
        viewer.setEmail(EmailAddress.normalize(email));
        viewer.setFirstName(name == null ? "" : name.trim());
        viewer.setLastName("");
        viewer.setPassword(passwordEncoder.encode(rawPassword));
        viewer.setEnabled(true);
        viewer.setRole(Role.VIEWER);

        return new CreatedViewer(userRepository.save(viewer), rawPassword);
    }

    public void deleteViewer(Long viewerId) {
        userRepository.deleteById(viewerId);
    }

    private String generatePassword() {
        StringBuilder password = new StringBuilder(PASSWORD_LENGTH);
        for (int i = 0; i < PASSWORD_LENGTH; i++) {
            password.append(ALPHABET.charAt(random.nextInt(ALPHABET.length())));
        }
        return password.toString();
    }
}
