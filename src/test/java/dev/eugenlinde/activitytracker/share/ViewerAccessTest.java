package dev.eugenlinde.activitytracker.share;

import static org.junit.jupiter.api.Assertions.*;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.*;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.jsonPath;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

import dev.eugenlinde.activitytracker.TestcontainersConfiguration;
import dev.eugenlinde.activitytracker.demo.DemoTestCleanup;
import dev.eugenlinde.activitytracker.demo.service.DemoDataService;
import dev.eugenlinde.activitytracker.user.UserRepository;
import dev.eugenlinde.activitytracker.user.model.Role;
import dev.eugenlinde.activitytracker.user.model.User;
import javax.sql.DataSource;
import org.junit.jupiter.api.AfterEach;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.boot.webmvc.test.autoconfigure.AutoConfigureMockMvc;
import org.springframework.context.annotation.Import;
import org.springframework.http.MediaType;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.mock.web.MockMultipartFile;
import org.springframework.security.crypto.password.PasswordEncoder;
import org.springframework.test.context.ActiveProfiles;
import org.springframework.test.web.servlet.MockMvc;
import org.springframework.test.web.servlet.request.MockHttpServletRequestBuilder;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.ObjectMapper;

@SpringBootTest
@AutoConfigureMockMvc
@Import(TestcontainersConfiguration.class)
@ActiveProfiles("test")
class ViewerAccessTest {
    private static final String OWNER_ONE = "viewer-access-owner-one@example.com";
    private static final String OWNER_TWO = "viewer-access-owner-two@example.com";
    private static final String OTHER_OWNER = "viewer-access-other-owner@example.com";
    private static final String FULL_ACCOUNT = "viewer-access-full@example.com";
    private static final String VIEWER = "viewer-access-viewer@example.com";
    private static final String OWNER_PASSWORD = "correct-horse";
    private static final String DAY = "2026-11-10";
    private static final String ACTIVITY_JSON =
            "{\"activityType\":\"RUNNING\",\"startedAt\":\"2026-11-10T08:00:00Z\",\"notes\":\"%s\"}";
    private static final String CLIENT_ERROR =
            "{\"name\":\"TypeError\",\"frames\":[\"assets/index.js:1:1\"],\"route\":\"/shares\"}";
    private static final String[] EMAILS = {
        OWNER_ONE, OWNER_TWO, OTHER_OWNER, FULL_ACCOUNT, VIEWER, DemoDataService.DEMO_EMAIL
    };

    @Autowired
    private MockMvc mockMvc;

    @Autowired
    private ObjectMapper objectMapper;

    @Autowired
    private UserRepository userRepository;

    @Autowired
    private PasswordEncoder passwordEncoder;

    @Autowired
    private DataSource dataSource;

    @Autowired
    private DemoDataService demoDataService;

    private User ownerOne;
    private User ownerTwo;
    private User otherOwner;
    private String ownerOneToken;
    private String ownerTwoToken;
    private String otherOwnerToken;
    private long activityId;
    private long mediaId;

    @BeforeEach
    void setUp() throws Exception {
        DemoTestCleanup.deleteUsersWithAllTheirRows(dataSource, EMAILS);
        ownerOne = saveUser(OWNER_ONE, Role.USER);
        ownerTwo = saveUser(OWNER_TWO, Role.USER);
        otherOwner = saveUser(OTHER_OWNER, Role.USER);
        saveUser(FULL_ACCOUNT, Role.USER);
        ownerOneToken = logIn(OWNER_ONE, OWNER_PASSWORD).get("token").asText();
        ownerTwoToken = logIn(OWNER_TWO, OWNER_PASSWORD).get("token").asText();
        otherOwnerToken = logIn(OTHER_OWNER, OWNER_PASSWORD).get("token").asText();

        String created = mockMvc.perform(
                        json(post("/api/activities"), ACTIVITY_JSON.formatted("shared run"), ownerOneToken))
                .andExpect(status().isCreated())
                .andReturn()
                .getResponse()
                .getContentAsString();
        activityId = objectMapper.readTree(created).get("id").asLong();
        String media = mockMvc.perform(multipart("/api/activities/" + activityId + "/media")
                        .file(new MockMultipartFile("file", "a.jpg", "image/jpeg", new byte[] {1, 2, 3}))
                        .header("Authorization", bearer(ownerOneToken)))
                .andExpect(status().isCreated())
                .andReturn()
                .getResponse()
                .getContentAsString();
        mediaId = objectMapper.readTree(media).get("id").asLong();
    }

    @AfterEach
    void cleanUp() {
        DemoTestCleanup.deleteUsersWithAllTheirRows(dataSource, EMAILS);
    }

    @Test
    void sharingWithANewAddress_createsAViewerWhoCanLogInWithTheReturnedPassword() throws Exception {
        JsonNode created = share(ownerOneToken, VIEWER, "Coach Mari");

        String password = created.get("password").asText();
        assertEquals(20, password.length());
        assertEquals("Coach Mari", created.get("name").asText());
        User viewer = userRepository.findByEmail(VIEWER).orElseThrow();
        assertEquals(Role.VIEWER, viewer.getRole());
        assertTrue(viewer.isEnabled());
        assertNotEquals(password, viewer.getPassword());
        assertTrue(passwordEncoder.matches(password, viewer.getPassword()));

        JsonNode login = logIn(VIEWER, password);
        assertEquals("VIEWER", login.get("role").asText());
    }

    @Test
    void loginResponse_carriesTheRoleOfTheUser() throws Exception {
        assertEquals("USER", logIn(OWNER_ONE, OWNER_PASSWORD).get("role").asText());
    }

    @Test
    void sharingAgainByASecondOwner_returnsNoPasswordAndCreatesNoSecondUser() throws Exception {
        share(ownerOneToken, VIEWER, "Coach Mari");

        JsonNode second = share(ownerTwoToken, VIEWER, "Ignored");

        assertTrue(second.get("password").isNull());
        assertEquals("Coach Mari", second.get("name").asText());
        assertEquals(1, countUsers(VIEWER));
    }

    @Test
    void sharingTwiceWithTheSameOwner_returns409() throws Exception {
        share(ownerOneToken, VIEWER, null);

        mockMvc.perform(json(post("/api/shares"), shareBody(VIEWER, null), ownerOneToken))
                .andExpect(status().isConflict());
        assertEquals(1, countUsers(VIEWER));
    }

    @Test
    void sharingTwiceWithDifferentCapitals_returns409AndLeavesOneViewer() throws Exception {
        share(ownerOneToken, "Viewer-Access-Viewer@Example.com", null);

        mockMvc.perform(json(post("/api/shares"), shareBody(VIEWER, null), ownerOneToken))
                .andExpect(status().isConflict());

        assertEquals(1, countUsersIgnoringCase(VIEWER));
        assertEquals(1, countSharesOfViewer(VIEWER));
    }

    @Test
    void sharingWithDifferentCapitalsFromTwoOwners_givesOneViewerAndNoSecondPassword() throws Exception {
        share(ownerOneToken, "Viewer-Access-Viewer@Example.com", null);

        JsonNode second = share(ownerTwoToken, VIEWER, null);

        assertTrue(second.get("password").isNull());
        assertEquals(1, countUsersIgnoringCase(VIEWER));
    }

    @Test
    void viewerCreatedWithCapitals_logsInWithLowerAndUpperCase() throws Exception {
        JsonNode created = share(ownerOneToken, "Viewer-Access-Viewer@Example.com", null);
        String password = created.get("password").asText();

        assertEquals(VIEWER, created.get("email").asText());
        assertEquals("VIEWER", logIn(VIEWER, password).get("role").asText());
        assertEquals("VIEWER", logIn(VIEWER.toUpperCase(), password).get("role").asText());
    }

    @Test
    void viewer_readsOnlyWhatWasSharedWithThem() throws Exception {
        String password = share(ownerOneToken, VIEWER, null).get("password").asText();
        String token = logIn(VIEWER, password).get("token").asText();

        mockMvc.perform(get("/api/shares/received").header("Authorization", bearer(token)))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$[0].ownerId").value(ownerOne.getId()))
                .andExpect(jsonPath("$[0].name").value((Object) null));
        mockMvc.perform(get("/api/activities")
                        .param("ownerId", String.valueOf(ownerOne.getId()))
                        .header("Authorization", bearer(token)))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$[0].id").value(activityId));
        mockMvc.perform(get("/api/activities/" + activityId + "/media").header("Authorization", bearer(token)))
                .andExpect(status().isOk());
        mockMvc.perform(get("/api/media/" + mediaId).header("Authorization", bearer(token)))
                .andExpect(status().isOk());
        mockMvc.perform(json(post("/api/client-errors"), CLIENT_ERROR, token)).andExpect(status().isNoContent());
        mockMvc.perform(get("/api/activities").header("Authorization", bearer(token)))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$").isEmpty());

        mockMvc.perform(get("/api/activities")
                        .param("ownerId", String.valueOf(otherOwner.getId()))
                        .header("Authorization", bearer(token)))
                .andExpect(status().isForbidden());
    }

    @Test
    void viewer_isRefusedEverythingElse() throws Exception {
        String password = share(ownerOneToken, VIEWER, null).get("password").asText();
        String token = logIn(VIEWER, password).get("token").asText();
        long shareId = ownerShareId();

        assertForbidden(json(post("/api/activities"), ACTIVITY_JSON.formatted("x"), token));
        assertForbidden(json(put("/api/activities/" + activityId), ACTIVITY_JSON.formatted("x"), token));
        assertForbidden(delete("/api/activities/" + activityId).header("Authorization", bearer(token)));
        assertForbidden(get("/api/activities/" + activityId).header("Authorization", bearer(token)));

        assertForbidden(get("/api/weights").param("from", DAY).param("to", DAY).header("Authorization", bearer(token)));
        assertForbidden(get("/api/weights/" + DAY).header("Authorization", bearer(token)));
        assertForbidden(json(put("/api/weights/" + DAY), "{\"weightKg\":80.0}", token));
        assertForbidden(delete("/api/weights/" + DAY).header("Authorization", bearer(token)));

        assertForbidden(get("/api/steps/summary").header("Authorization", bearer(token)));
        assertForbidden(get("/api/steps/goal").header("Authorization", bearer(token)));
        assertForbidden(json(put("/api/steps/goal"), "{\"goal\":9000}", token));
        assertForbidden(json(put("/api/steps/" + DAY), "{\"steps\":1000}", token));
        assertForbidden(delete("/api/steps/" + DAY).header("Authorization", bearer(token)));

        assertForbidden(
                get("/api/body-fat").param("from", DAY).param("to", DAY).header("Authorization", bearer(token)));
        assertForbidden(json(put("/api/body-fat/" + DAY), "{\"percent\":20.0}", token));
        assertForbidden(delete("/api/body-fat/" + DAY).header("Authorization", bearer(token)));

        assertForbidden(get("/api/diet").param("from", DAY).param("to", DAY).header("Authorization", bearer(token)));
        assertForbidden(json(put("/api/diet/" + DAY), "{\"status\":\"MORE\",\"comment\":\"x\"}", token));
        assertForbidden(delete("/api/diet/" + DAY).header("Authorization", bearer(token)));

        assertForbidden(multipart("/api/activities/" + activityId + "/media")
                .file(new MockMultipartFile("file", "a.jpg", "image/jpeg", new byte[] {1, 2, 3}))
                .header("Authorization", bearer(token)));
        assertForbidden(delete("/api/media/" + mediaId).header("Authorization", bearer(token)));

        assertForbidden(multipart("/api/imports/preview")
                .file(new MockMultipartFile("file", "a.csv", "text/csv", "a,b\n".getBytes()))
                .header("Authorization", bearer(token)));
        assertForbidden(json(post("/api/imports/confirm"), "{}", token));
        assertForbidden(get("/api/garmin").header("Authorization", bearer(token)));
        assertForbidden(json(post("/api/garmin"), "{}", token));
        assertForbidden(get("/api/apple-health").header("Authorization", bearer(token)));
        assertForbidden(post("/api/apple-health/token").header("Authorization", bearer(token)));

        assertForbidden(get("/api/shares").header("Authorization", bearer(token)));
        assertForbidden(json(post("/api/shares"), shareBody(OWNER_TWO, null), token));
        assertForbidden(delete("/api/shares/" + shareId).header("Authorization", bearer(token)));
    }

    @Test
    void sharing_isRefusedForOwnDemoAndFullAccountAddresses_andCreatesNothing() throws Exception {
        mockMvc.perform(json(post("/api/shares"), shareBody(OWNER_ONE, null), ownerOneToken))
                .andExpect(status().isBadRequest());
        mockMvc.perform(json(post("/api/shares"), shareBody(DemoDataService.DEMO_EMAIL, null), ownerOneToken))
                .andExpect(status().isBadRequest());
        demoDataService.reset();
        mockMvc.perform(json(post("/api/shares"), shareBody(DemoDataService.DEMO_EMAIL, null), ownerOneToken))
                .andExpect(status().isBadRequest());
        String body = mockMvc.perform(json(post("/api/shares"), shareBody(FULL_ACCOUNT, null), ownerOneToken))
                .andExpect(status().isBadRequest())
                .andReturn()
                .getResponse()
                .getContentAsString();

        assertEquals("This address belongs to an account that cannot be a viewer", body);
        assertEquals(0, countShares());
        assertEquals(
                Role.USER,
                userRepository.findByEmail(FULL_ACCOUNT).orElseThrow().getRole());
        assertEquals(
                Role.DEMO,
                userRepository
                        .findByEmail(DemoDataService.DEMO_EMAIL)
                        .orElseThrow()
                        .getRole());
    }

    @Test
    void revokingOneOfTwoShares_keepsTheViewer_andRevokingTheLastDeletesIt() throws Exception {
        String password = share(ownerOneToken, VIEWER, null).get("password").asText();
        share(ownerTwoToken, VIEWER, null);
        String oldToken = logIn(VIEWER, password).get("token").asText();

        mockMvc.perform(delete("/api/shares/" + ownerShareId(ownerOneToken))
                        .header("Authorization", bearer(ownerOneToken)))
                .andExpect(status().isNoContent());
        assertEquals(1, countUsers(VIEWER));
        logIn(VIEWER, password);

        mockMvc.perform(delete("/api/shares/" + ownerShareId(ownerTwoToken))
                        .header("Authorization", bearer(ownerTwoToken)))
                .andExpect(status().isNoContent());

        assertEquals(0, countUsers(VIEWER));
        assertEquals(0, countSharesOfViewer(VIEWER));
        mockMvc.perform(post("/api/auth/login")
                        .contentType(MediaType.APPLICATION_JSON)
                        .content("{\"email\":\"" + VIEWER + "\",\"password\":\"" + password + "\"}"))
                .andExpect(status().isUnauthorized());
        mockMvc.perform(get("/api/shares/received").header("Authorization", bearer(oldToken)))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$").isEmpty());
        mockMvc.perform(get("/api/activities")
                        .param("ownerId", String.valueOf(ownerOne.getId()))
                        .header("Authorization", bearer(oldToken)))
                .andExpect(status().isForbidden());
    }

    @Test
    void sharingAgainAfterTheViewerWasDeleted_createsANewAccountWithANewPassword() throws Exception {
        String first = share(ownerOneToken, VIEWER, null).get("password").asText();
        mockMvc.perform(delete("/api/shares/" + ownerShareId(ownerOneToken))
                        .header("Authorization", bearer(ownerOneToken)))
                .andExpect(status().isNoContent());

        String second = share(ownerOneToken, VIEWER, null).get("password").asText();

        assertNotEquals(first, second);
        assertEquals(1, countUsers(VIEWER));
        assertEquals("VIEWER", logIn(VIEWER, second).get("role").asText());
    }

    @Test
    void revokingAShareWithAFullAccount_neverDeletesThatAccount() throws Exception {
        User full = userRepository.findByEmail(FULL_ACCOUNT).orElseThrow();
        new JdbcTemplate(dataSource)
                .update(
                        "insert into shares (owner_id, viewer_id, created_at) values (?, ?, now())",
                        ownerOne.getId(),
                        full.getId());

        mockMvc.perform(delete("/api/shares/" + ownerShareId(ownerOneToken))
                        .header("Authorization", bearer(ownerOneToken)))
                .andExpect(status().isNoContent());

        assertEquals(1, countUsers(FULL_ACCOUNT));
    }

    @Test
    void demoToken_stillCannotCreateShares() throws Exception {
        demoDataService.reset();
        String body = mockMvc.perform(post("/api/auth/demo"))
                .andExpect(status().isOk())
                .andReturn()
                .getResponse()
                .getContentAsString();
        JsonNode login = objectMapper.readTree(body);
        assertEquals("DEMO", login.get("role").asText());

        assertForbidden(json(
                post("/api/shares"), shareBody(VIEWER, null), login.get("token").asText()));
        assertEquals(0, countUsers(VIEWER));
    }

    private JsonNode share(String token, String email, String name) throws Exception {
        String body = mockMvc.perform(json(post("/api/shares"), shareBody(email, name), token))
                .andExpect(status().isCreated())
                .andReturn()
                .getResponse()
                .getContentAsString();
        return objectMapper.readTree(body);
    }

    private String shareBody(String email, String name) {
        return name == null
                ? "{\"email\":\"" + email + "\"}"
                : "{\"email\":\"" + email + "\",\"name\":\"" + name + "\"}";
    }

    private long ownerShareId() throws Exception {
        return ownerShareId(ownerOneToken);
    }

    private long ownerShareId(String ownerToken) throws Exception {
        String body = mockMvc.perform(get("/api/shares").header("Authorization", bearer(ownerToken)))
                .andExpect(status().isOk())
                .andReturn()
                .getResponse()
                .getContentAsString();
        return objectMapper.readTree(body).get(0).get("id").asLong();
    }

    private void assertForbidden(org.springframework.test.web.servlet.RequestBuilder request) throws Exception {
        mockMvc.perform(request).andExpect(status().isForbidden());
    }

    private int countUsers(String email) {
        return new JdbcTemplate(dataSource)
                .queryForObject("select count(*) from users where email = ?", Integer.class, email);
    }

    private int countUsersIgnoringCase(String email) {
        return new JdbcTemplate(dataSource)
                .queryForObject("select count(*) from users where lower(email) = lower(?)", Integer.class, email);
    }

    private int countShares() {
        return new JdbcTemplate(dataSource)
                .queryForObject(
                        "select count(*) from shares where owner_id in (?, ?, ?)",
                        Integer.class,
                        ownerOne.getId(),
                        ownerTwo.getId(),
                        otherOwner.getId());
    }

    private int countSharesOfViewer(String email) {
        return new JdbcTemplate(dataSource)
                .queryForObject(
                        "select count(*) from shares where viewer_id in (select id from users where email = ?)",
                        Integer.class,
                        email);
    }

    private User saveUser(String email, Role role) {
        User user = new User();
        user.setEmail(email);
        user.setPassword(passwordEncoder.encode(OWNER_PASSWORD));
        user.setFirstName("Ann");
        user.setLastName("Lee");
        user.setEnabled(true);
        user.setRole(role);
        return userRepository.save(user);
    }

    private JsonNode logIn(String email, String password) throws Exception {
        String body = mockMvc.perform(post("/api/auth/login")
                        .contentType(MediaType.APPLICATION_JSON)
                        .content("{\"email\":\"" + email + "\",\"password\":\"" + password + "\"}"))
                .andExpect(status().isOk())
                .andReturn()
                .getResponse()
                .getContentAsString();
        return objectMapper.readTree(body);
    }

    private String bearer(String token) {
        return "Bearer " + token;
    }

    private MockHttpServletRequestBuilder json(MockHttpServletRequestBuilder builder, String body, String token) {
        return builder.header("Authorization", bearer(token))
                .contentType(MediaType.APPLICATION_JSON)
                .content(body);
    }
}
