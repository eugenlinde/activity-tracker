package dev.eugenlinde.activitytracker.user.service;

import static org.junit.jupiter.api.Assertions.*;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.*;

import dev.eugenlinde.activitytracker.user.UserRepository;
import dev.eugenlinde.activitytracker.user.model.Role;
import dev.eugenlinde.activitytracker.user.model.User;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.springframework.security.crypto.bcrypt.BCryptPasswordEncoder;

class ViewerAccountServiceTest {
    private final UserRepository mockedUserRepository = mock(UserRepository.class);
    private final BCryptPasswordEncoder passwordEncoder = new BCryptPasswordEncoder(4);
    private ViewerAccountService service;

    @BeforeEach
    void setUp() {
        service = new ViewerAccountService(mockedUserRepository, passwordEncoder);
        when(mockedUserRepository.save(any(User.class))).thenAnswer(invocation -> invocation.getArgument(0));
    }

    @Test
    void createViewer_buildsEnabledViewerWithHashedPassword() {
        ViewerAccountService.CreatedViewer created = service.createViewer("coach@example.com", "Coach Mari");

        User user = created.user();
        assertEquals(Role.VIEWER, user.getRole());
        assertTrue(user.isEnabled());
        assertEquals("coach@example.com", user.getEmail());
        assertEquals("Coach Mari", user.getFirstName());
        assertEquals("", user.getLastName());
        assertNotEquals(created.password(), user.getPassword());
        assertTrue(passwordEncoder.matches(created.password(), user.getPassword()));
        verify(mockedUserRepository).save(user);
    }

    @Test
    void createViewer_storesTrimmedLowerCaseAddress() {
        User user = service.createViewer(" New.Viewer@Example.com ", null).user();

        assertEquals("new.viewer@example.com", user.getEmail());
    }

    @Test
    void createViewer_passwordIsTwentyLettersAndDigits() {
        String password = service.createViewer("a@example.com", null).password();

        assertEquals(20, password.length());
        assertTrue(password.matches("[A-Za-z0-9]{20}"));
    }

    @Test
    void createViewer_twoCallsGiveDifferentPasswords() {
        String first = service.createViewer("a@example.com", null).password();
        String second = service.createViewer("b@example.com", null).password();

        assertNotEquals(first, second);
    }

    @Test
    void createViewer_whenNameBlankOrNull_storesEmptyString() {
        assertEquals("", service.createViewer("a@example.com", "   ").user().getFirstName());
        assertEquals("", service.createViewer("b@example.com", null).user().getFirstName());
    }

    @Test
    void createViewer_trimsName() {
        assertEquals(
                "Mari", service.createViewer("a@example.com", "  Mari ").user().getFirstName());
    }

    @Test
    void deleteViewer_deletesTheUser() {
        service.deleteViewer(7L);

        verify(mockedUserRepository).deleteById(7L);
    }
}
