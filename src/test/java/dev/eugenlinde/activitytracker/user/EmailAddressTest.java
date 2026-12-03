package dev.eugenlinde.activitytracker.user;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertNull;

import org.junit.jupiter.api.Test;

class EmailAddressTest {
    @Test
    void normalize_whenNull_returnsNull() {
        assertNull(EmailAddress.normalize(null));
    }

    @Test
    void normalize_removesSurroundingSpacesAndTabs() {
        assertEquals("a@example.com", EmailAddress.normalize(" \t a@example.com\t  "));
    }

    @Test
    void normalize_lowerCasesCapitals() {
        assertEquals("anna@example.com", EmailAddress.normalize("Anna@Example.COM"));
    }

    @Test
    void normalize_leavesNormalAddressUnchanged() {
        assertEquals("anna@example.com", EmailAddress.normalize("anna@example.com"));
    }
}
