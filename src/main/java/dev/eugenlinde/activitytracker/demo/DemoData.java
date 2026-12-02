package dev.eugenlinde.activitytracker.demo;

import dev.eugenlinde.activitytracker.activity.model.ActivityType;
import dev.eugenlinde.activitytracker.activity.model.Session;
import dev.eugenlinde.activitytracker.diet.model.DietStatus;

import java.math.BigDecimal;
import java.time.Duration;
import java.time.Instant;
import java.time.LocalDate;
import java.util.List;

public record DemoData(
        List<WeightPoint> weights,
        List<BodyFatPoint> bodyFats,
        List<StepsPoint> steps,
        List<DietPoint> diets,
        List<ActivityPoint> activities
) {
    public record WeightPoint(LocalDate date, BigDecimal weightKg) {
    }

    public record BodyFatPoint(LocalDate date, BigDecimal bodyFatPercent) {
    }

    public record StepsPoint(LocalDate date, int steps) {
    }

    public record DietPoint(LocalDate date, DietStatus status, String comment) {
    }

    public record ActivityPoint(ActivityType activityType, Instant startedAt, Duration duration, Session details) {
    }
}
