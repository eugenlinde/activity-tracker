package dev.eugenlinde.activitytracker.bodyfat.dto;

import jakarta.validation.constraints.DecimalMax;
import jakarta.validation.constraints.DecimalMin;
import jakarta.validation.constraints.Digits;
import jakarta.validation.constraints.NotNull;

import java.math.BigDecimal;

public record BodyFatRequest(
        @NotNull
        @DecimalMin("3.0")
        @DecimalMax("60.0")
        @Digits(integer = 2, fraction = 1)
        BigDecimal bodyFatPercent
) {
}
