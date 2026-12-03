package dev.eugenlinde.activitytracker.share.dto;

import dev.eugenlinde.activitytracker.user.EmailAddress;
import jakarta.validation.constraints.Email;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotNull;
import jakarta.validation.constraints.Size;

public record ShareRequest(
        @Email @NotNull @NotBlank String email,
        @Size(max = 100) String name
) {
    public ShareRequest {
        email = EmailAddress.normalize(email);
    }
}
