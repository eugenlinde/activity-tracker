package dev.eugenlinde.activitytracker.e2e;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertSame;
import static org.junit.jupiter.api.Assertions.assertTrue;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.never;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;

import dev.eugenlinde.activitytracker.user.UserRepository;
import dev.eugenlinde.activitytracker.user.model.Role;
import dev.eugenlinde.activitytracker.user.model.User;
import java.util.Optional;
import org.junit.jupiter.api.Test;
import org.mockito.ArgumentCaptor;
import org.springframework.security.crypto.bcrypt.BCryptPasswordEncoder;
import org.springframework.security.crypto.password.PasswordEncoder;

class TestAccountServiceTest {
    private static final String PASSWORD = "a-long-enough-test-password-0123";

    private final UserRepository userRepository = mock(UserRepository.class);
    private final PasswordEncoder passwordEncoder = new BCryptPasswordEncoder(4);

    @Test
    void ensure_withoutAPassword_createsNothing() {
        new TestAccountService(userRepository, passwordEncoder, "").ensure();

        verify(userRepository, never()).save(any());
    }

    @Test
    void ensure_withAShortPassword_createsNothing() {
        new TestAccountService(userRepository, passwordEncoder, "short").ensure();

        verify(userRepository, never()).save(any());
    }

    @Test
    void ensure_withAPassword_createsAnEnabledUserThatCanSignInWithIt() {
        when(userRepository.findByEmail(TestAccountService.TEST_EMAIL)).thenReturn(Optional.empty());

        new TestAccountService(userRepository, passwordEncoder, PASSWORD).ensure();

        ArgumentCaptor<User> saved = ArgumentCaptor.forClass(User.class);
        verify(userRepository).save(saved.capture());
        User user = saved.getValue();
        assertEquals(TestAccountService.TEST_EMAIL, user.getEmail());
        assertEquals(Role.USER, user.getRole());
        assertTrue(user.isEnabled());
        assertTrue(passwordEncoder.matches(PASSWORD, user.getPassword()));
    }

    @Test
    void ensure_whenTheUserExists_givesItTheNewPassword() {
        User existing = new User();
        existing.setEmail(TestAccountService.TEST_EMAIL);
        existing.setPassword(passwordEncoder.encode("an-older-test-password-000000000"));
        when(userRepository.findByEmail(TestAccountService.TEST_EMAIL)).thenReturn(Optional.of(existing));

        new TestAccountService(userRepository, passwordEncoder, PASSWORD).ensure();

        ArgumentCaptor<User> saved = ArgumentCaptor.forClass(User.class);
        verify(userRepository).save(saved.capture());
        assertSame(existing, saved.getValue());
        assertTrue(passwordEncoder.matches(PASSWORD, existing.getPassword()));
    }
}
