package dev.eugenlinde.activitytracker.authentication;

import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.*;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.*;

import dev.eugenlinde.activitytracker.TestcontainersConfiguration;
import dev.eugenlinde.activitytracker.user.UserRepository;
import dev.eugenlinde.activitytracker.user.model.User;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.boot.webmvc.test.autoconfigure.AutoConfigureMockMvc;
import org.springframework.context.annotation.Import;
import org.springframework.http.MediaType;
import org.springframework.security.crypto.password.PasswordEncoder;
import org.springframework.test.context.ActiveProfiles;
import org.springframework.test.web.servlet.MockMvc;
import org.springframework.transaction.annotation.Transactional;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.ObjectMapper;

@SpringBootTest
@AutoConfigureMockMvc
@Import(TestcontainersConfiguration.class)
@ActiveProfiles("test")
@Transactional
class AuthenticationFlowTest {
    private static final String EMAIL = "auth-flow@example.com";
    private static final String PASSWORD = "correct-horse";

    @Autowired
    private MockMvc mockMvc;

    @Autowired
    private ObjectMapper objectMapper;

    @Autowired
    private UserRepository userRepository;

    @Autowired
    private PasswordEncoder passwordEncoder;

    @Test
    void signup_endpointIsGone_createsNoUser() throws Exception {
        String email = "signup-gone@example.com";

        mockMvc.perform(post("/api/auth/signup")
                        .contentType(MediaType.APPLICATION_JSON)
                        .content("{\"email\":\"" + email
                                + "\",\"password\":\"long-enough-pw\",\"firstName\":\"Ann\",\"lastName\":\"Lee\"}"))
                .andExpect(status().isNotFound());

        assertFalse(userRepository.existsByEmail(email));
    }

    @Test
    void login_withCorrectCredentials_returnsTokenThatAuthenticatesApiRequests() throws Exception {
        createUser();

        String token = logIn(EMAIL, PASSWORD);

        mockMvc.perform(get("/api/activities").header("Authorization", "Bearer " + token))
                .andExpect(status().isOk());
    }

    @Test
    void login_withOtherCapitalsAndSurroundingSpaces_returnsTokenThatAuthenticatesApiRequests() throws Exception {
        createUser();

        String token = logIn("AUTH-FLOW@Example.com", PASSWORD);
        String spaced = logIn("  auth-flow@example.com ", PASSWORD);

        mockMvc.perform(get("/api/activities").header("Authorization", "Bearer " + token))
                .andExpect(status().isOk());
        mockMvc.perform(get("/api/activities").header("Authorization", "Bearer " + spaced))
                .andExpect(status().isOk());
    }

    @Test
    void login_whenAddressStoredWithCapitals_worksWithLowerCase() throws Exception {
        User user = new User();
        user.setEmail("Stored-Caps@Example.com");
        user.setPassword(passwordEncoder.encode(PASSWORD));
        user.setFirstName("Ann");
        user.setLastName("Lee");
        user.setEnabled(true);
        userRepository.save(user);

        logIn("stored-caps@example.com", PASSWORD);
    }

    @Test
    void login_withOtherCapitalsAndWrongPassword_returnsSame401() throws Exception {
        createUser();
        String wrongPasswordBody = mockMvc.perform(loginRequest(EMAIL, "wrong-password"))
                .andReturn()
                .getResponse()
                .getContentAsString();

        mockMvc.perform(loginRequest("AUTH-FLOW@Example.com", "wrong-password"))
                .andExpect(status().isUnauthorized())
                .andExpect(content().string(wrongPasswordBody));
    }

    @Test
    void login_response_carriesTheRoleOfTheUser() throws Exception {
        createUser();

        mockMvc.perform(loginRequest(EMAIL, PASSWORD))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.role").value("USER"));
    }

    @Test
    void login_withWrongPassword_returns401() throws Exception {
        createUser();

        mockMvc.perform(loginRequest(EMAIL, "wrong-password")).andExpect(status().isUnauthorized());
    }

    @Test
    void login_withUnknownEmail_returnsSame401AsWrongPassword() throws Exception {
        createUser();
        String wrongPasswordBody = mockMvc.perform(loginRequest(EMAIL, "wrong-password"))
                .andReturn()
                .getResponse()
                .getContentAsString();

        mockMvc.perform(loginRequest("nobody@example.com", PASSWORD))
                .andExpect(status().isUnauthorized())
                .andExpect(content().string(wrongPasswordBody));
    }

    @Test
    void apiRequest_withoutToken_returns401() throws Exception {
        mockMvc.perform(get("/api/activities")).andExpect(status().isUnauthorized());
    }

    @Test
    void apiRequest_withTamperedToken_returns401() throws Exception {
        createUser();
        String token = logIn(EMAIL, PASSWORD);
        String tampered = token.substring(0, token.length() - 2) + (token.endsWith("A") ? "BB" : "AA");

        mockMvc.perform(get("/api/activities").header("Authorization", "Bearer " + tampered))
                .andExpect(status().isUnauthorized());
    }

    private void createUser() {
        User user = new User();
        user.setEmail(EMAIL);
        user.setPassword(passwordEncoder.encode(PASSWORD));
        user.setFirstName("Ann");
        user.setLastName("Lee");
        user.setEnabled(true);
        userRepository.save(user);
    }

    private org.springframework.test.web.servlet.request.MockHttpServletRequestBuilder loginRequest(
            String email, String password) {
        return post("/api/auth/login")
                .contentType(MediaType.APPLICATION_JSON)
                .content("{\"email\":\"" + email + "\",\"password\":\"" + password + "\"}");
    }

    private String logIn(String email, String password) throws Exception {
        String body = mockMvc.perform(loginRequest(email, password))
                .andExpect(status().isOk())
                .andReturn()
                .getResponse()
                .getContentAsString();
        JsonNode json = objectMapper.readTree(body);
        return json.get("token").asText();
    }
}
