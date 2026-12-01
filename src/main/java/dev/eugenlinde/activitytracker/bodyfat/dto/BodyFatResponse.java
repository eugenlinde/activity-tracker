package dev.eugenlinde.activitytracker.bodyfat.dto;

import dev.eugenlinde.activitytracker.bodyfat.model.BodyFatEntry;

import java.math.BigDecimal;
import java.time.LocalDate;

public record BodyFatResponse(LocalDate date, BigDecimal bodyFatPercent) {
    public static BodyFatResponse from(BodyFatEntry entry) {
        return new BodyFatResponse(entry.getEntryDate(), entry.getBodyFatPercent());
    }
}
