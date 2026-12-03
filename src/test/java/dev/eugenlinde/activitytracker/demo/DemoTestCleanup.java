package dev.eugenlinde.activitytracker.demo;

import javax.sql.DataSource;
import org.springframework.jdbc.core.JdbcTemplate;

public final class DemoTestCleanup {
    private DemoTestCleanup() {}

    public static void deleteUsersWithAllTheirRows(DataSource dataSource, String... emails) {
        JdbcTemplate jdbc = new JdbcTemplate(dataSource);
        for (String email : emails) {
            String ids = "(select id from users where email = ?)";
            jdbc.update(
                    "delete from media where activity_id in (select id from activities where user_id in " + ids + ")",
                    email);
            jdbc.update("delete from activities where user_id in " + ids, email);
            jdbc.update("delete from weight_entries where user_id in " + ids, email);
            jdbc.update("delete from body_fat_entries where user_id in " + ids, email);
            jdbc.update("delete from step_entries where user_id in " + ids, email);
            jdbc.update("delete from diet_entries where user_id in " + ids, email);
            jdbc.update("delete from garmin_connections where user_id in " + ids, email);
            jdbc.update("delete from apple_health_connections where user_id in " + ids, email);
            jdbc.update("delete from shares where owner_id in " + ids + " or viewer_id in " + ids, email, email);
            jdbc.update("delete from users where email = ?", email);
        }
    }
}
