package dev.eugenlinde.activitytracker.demo;

import dev.eugenlinde.activitytracker.activity.model.ActivityType;
import dev.eugenlinde.activitytracker.activity.model.Exercise;
import dev.eugenlinde.activitytracker.activity.model.Session;
import dev.eugenlinde.activitytracker.activity.model.WorkoutSet;
import dev.eugenlinde.activitytracker.demo.DemoData.ActivityPoint;
import dev.eugenlinde.activitytracker.demo.DemoData.BodyFatPoint;
import dev.eugenlinde.activitytracker.demo.DemoData.DietPoint;
import dev.eugenlinde.activitytracker.demo.DemoData.StepsPoint;
import dev.eugenlinde.activitytracker.demo.DemoData.WeightPoint;
import dev.eugenlinde.activitytracker.diet.model.DietStatus;
import org.springframework.stereotype.Component;

import java.math.BigDecimal;
import java.math.RoundingMode;
import java.time.DayOfWeek;
import java.time.Duration;
import java.time.LocalDate;
import java.time.ZoneOffset;
import java.util.ArrayList;
import java.util.List;
import java.util.Random;

@Component
public class DemoDataGenerator {
    static final int DAYS = 90;

    private static final long SEED = 20261202L;
    private static final int WEIGHT = 1;
    private static final int BODY_FAT = 2;
    private static final int STEPS = 3;
    private static final int STRENGTH = 4;
    private static final int AEROBIC = 5;
    private static final int DIET = 6;

    private static final List<String> DIET_COMMENTS = List.of(
            "Birthday cake at work",
            "Skipped lunch, busy day",
            "Dinner out with friends",
            "Meal prep paid off",
            "Late snack"
    );

    private static final List<Template> MONDAY = List.of(
            new Template("Back squat", 60, 2.5),
            new Template("Bench press", 50, 2.5),
            new Template("Barbell row", 45, 2.5),
            new Template("Overhead press", 30, 2.5)
    );

    private static final List<Template> WEDNESDAY = List.of(
            new Template("Deadlift", 80, 2.5),
            new Template("Lat pulldown", 45, 2.5),
            new Template("Leg press", 100, 5),
            new Template("Dumbbell shoulder press", 14, 1),
            new Template("Biceps curl", 10, 1)
    );

    private static final List<Template> FRIDAY = List.of(
            new Template("Front squat", 45, 2.5),
            new Template("Incline bench press", 40, 2.5),
            new Template("Seated cable row", 40, 2.5)
    );

    public DemoData generate(LocalDate today) {
        LocalDate first = today.minusDays(DAYS - 1);
        List<WeightPoint> weights = new ArrayList<>();
        List<StepsPoint> steps = new ArrayList<>();
        List<DietPoint> diets = new ArrayList<>();
        List<ActivityPoint> activities = new ArrayList<>();

        for (int i = 0; i < DAYS; i++) {
            LocalDate date = first.plusDays(i);
            weights.add(new WeightPoint(date, weight(date, i)));
            steps.add(new StepsPoint(date, steps(date)));
            DietPoint diet = diet(date);
            if (diet != null) {
                diets.add(diet);
            }
            if (i < DAYS - 1) {
                ActivityPoint activity = activity(date, i);
                if (activity != null) {
                    activities.add(activity);
                }
            }
        }

        return new DemoData(weights, bodyFats(first), steps, diets, activities);
    }

    private BigDecimal weight(LocalDate date, int i) {
        double value = 84.0 - 4.0 * i / 89 + wobble(random(date, WEIGHT), 0.4);
        return BigDecimal.valueOf(value).setScale(1, RoundingMode.HALF_UP);
    }

    private List<BodyFatPoint> bodyFats(LocalDate first) {
        List<BodyFatPoint> result = new ArrayList<>();
        int i = 0;
        int gap = 3;
        while (i < DAYS) {
            LocalDate date = first.plusDays(i);
            double value = 22.0 - 3.0 * i / 89 + wobble(random(date, BODY_FAT), 0.2);
            result.add(new BodyFatPoint(date, BigDecimal.valueOf(value).setScale(1, RoundingMode.HALF_UP)));
            i += gap;
            gap = gap == 3 ? 4 : 3;
        }
        return result;
    }

    private int steps(LocalDate date) {
        Random random = random(date, STEPS);
        DayOfWeek day = date.getDayOfWeek();
        boolean weekend = day == DayOfWeek.SATURDAY || day == DayOfWeek.SUNDAY;
        int base = weekend ? 6000 : 9500;
        int spread = weekend ? 1500 : 2000;
        int regular = base + (int) Math.round(wobble(random, spread));
        boolean lazy = random.nextInt(10) == 0;
        int lazySteps = 2000 + random.nextInt(1501);
        return lazy ? lazySteps : regular;
    }

    private DietPoint diet(LocalDate date) {
        Random random = random(date, DIET);
        boolean logged = random.nextInt(100) < 85;
        int roll = random.nextInt(100);
        boolean commented = random.nextInt(6) == 0;
        String comment = DIET_COMMENTS.get(random.nextInt(DIET_COMMENTS.size()));
        if (!logged) {
            return null;
        }
        DietStatus status;
        if (roll < 60) {
            status = DietStatus.ON_PLAN;
        } else if (roll < 75) {
            status = DietStatus.MORE;
        } else if (roll < 90) {
            status = DietStatus.LESS;
        } else {
            status = DietStatus.OUTSIDE;
        }
        return new DietPoint(date, status, commented ? comment : null);
    }

    private ActivityPoint activity(LocalDate date, int i) {
        return switch (date.getDayOfWeek()) {
            case MONDAY -> strength(date, i, MONDAY);
            case WEDNESDAY -> strength(date, i, WEDNESDAY);
            case FRIDAY -> strength(date, i, FRIDAY);
            case TUESDAY -> aerobic(date, ActivityType.RUNNING);
            case SATURDAY -> aerobic(date, ActivityType.CYCLING);
            default -> null;
        };
    }

    private ActivityPoint strength(LocalDate date, int i, List<Template> templates) {
        Random random = random(date, STRENGTH);
        int minutes = 55 + random.nextInt(16);
        int steps = (i / 7) / 2;
        List<Exercise> exercises = new ArrayList<>();
        for (Template template : templates) {
            double weight = template.start() + template.step() * steps;
            List<WorkoutSet> sets = new ArrayList<>();
            for (int s = 0; s < 3; s++) {
                sets.add(new WorkoutSet(weight, 8 + random.nextInt(3)));
            }
            exercises.add(new Exercise(template.name(), "8-10", "1-2", 3, null, null, sets));
        }
        return new ActivityPoint(
                ActivityType.WEIGHTS,
                date.atTime(17, 0).toInstant(ZoneOffset.UTC),
                Duration.ofMinutes(minutes),
                new Session("1", exercises)
        );
    }

    private ActivityPoint aerobic(LocalDate date, ActivityType type) {
        Random random = random(date, AEROBIC);
        int minutes = 25 + random.nextInt(26);
        return new ActivityPoint(
                type,
                date.atTime(6, 30).toInstant(ZoneOffset.UTC),
                Duration.ofMinutes(minutes),
                null
        );
    }

    private double wobble(Random random, double range) {
        return (random.nextDouble() * 2 - 1) * range;
    }

    private Random random(LocalDate date, int series) {
        long z = SEED + date.toEpochDay() * 0x9E3779B97F4A7C15L + series * 0xBF58476D1CE4E5B9L;
        z = (z ^ (z >>> 30)) * 0xBF58476D1CE4E5B9L;
        z = (z ^ (z >>> 27)) * 0x94D049BB133111EBL;
        z ^= z >>> 31;
        return new Random(z);
    }

    private record Template(String name, double start, double step) {
    }
}
