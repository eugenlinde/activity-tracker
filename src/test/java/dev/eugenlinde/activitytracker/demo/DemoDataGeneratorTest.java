package dev.eugenlinde.activitytracker.demo;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertNotNull;
import static org.junit.jupiter.api.Assertions.assertTrue;

import dev.eugenlinde.activitytracker.activity.model.ActivityType;
import dev.eugenlinde.activitytracker.activity.model.Exercise;
import dev.eugenlinde.activitytracker.activity.model.WorkoutSet;
import dev.eugenlinde.activitytracker.demo.DemoData.ActivityPoint;
import dev.eugenlinde.activitytracker.demo.DemoData.BodyFatPoint;
import dev.eugenlinde.activitytracker.demo.DemoData.DietPoint;
import dev.eugenlinde.activitytracker.demo.DemoData.StepsPoint;
import dev.eugenlinde.activitytracker.demo.DemoData.WeightPoint;
import jakarta.validation.Validation;
import jakarta.validation.Validator;
import jakarta.validation.ValidatorFactory;
import java.math.BigDecimal;
import java.time.DayOfWeek;
import java.time.LocalDate;
import java.time.ZoneOffset;
import java.time.temporal.ChronoUnit;
import java.util.HashSet;
import java.util.List;
import java.util.Set;
import java.util.stream.Collectors;
import java.util.stream.IntStream;
import org.junit.jupiter.api.AfterAll;
import org.junit.jupiter.api.BeforeAll;
import org.junit.jupiter.api.Test;

class DemoDataGeneratorTest {
    private static final LocalDate TODAY = LocalDate.of(2026, 12, 2);

    private static ValidatorFactory validatorFactory;
    private static Validator validator;

    private final DemoDataGenerator generator = new DemoDataGenerator();

    @BeforeAll
    static void setUpValidator() {
        validatorFactory = Validation.buildDefaultValidatorFactory();
        validator = validatorFactory.getValidator();
    }

    @AfterAll
    static void closeValidator() {
        validatorFactory.close();
    }

    @Test
    void weightAndSteps_haveExactlyOneEntryPerDayOfTheWindow() {
        DemoData data = generator.generate(TODAY);
        List<LocalDate> expected = IntStream.rangeClosed(0, 89)
                .mapToObj(i -> TODAY.minusDays(89 - i))
                .toList();

        assertEquals(expected, data.weights().stream().map(WeightPoint::date).toList());
        assertEquals(expected, data.steps().stream().map(StepsPoint::date).toList());
        assertEquals(90, data.weights().size());
        assertEquals(90, data.steps().size());
    }

    @Test
    void generate_withTheSameToday_returnsEqualData() {
        assertEquals(generator.generate(TODAY), generator.generate(TODAY));
    }

    @Test
    void generate_withAnotherToday_shiftsTheWindow() {
        DemoData next = generator.generate(TODAY.plusDays(1));

        assertEquals(TODAY.minusDays(88), next.weights().getFirst().date());
        assertEquals(TODAY.plusDays(1), next.weights().getLast().date());
        assertEquals(TODAY.plusDays(1), next.steps().getLast().date());
    }

    @Test
    void noSeriesHasAnEntryAfterToday_andNoActivityIsDatedToday() {
        DemoData data = generator.generate(TODAY);

        assertTrue(data.weights().stream().noneMatch(p -> p.date().isAfter(TODAY)));
        assertTrue(data.bodyFats().stream().noneMatch(p -> p.date().isAfter(TODAY)));
        assertTrue(data.steps().stream().noneMatch(p -> p.date().isAfter(TODAY)));
        assertTrue(data.diets().stream().noneMatch(p -> p.date().isAfter(TODAY)));
        assertTrue(data.activities().stream().noneMatch(a -> dateOf(a).isAfter(TODAY.minusDays(1))));
        assertTrue(data.activities().stream().noneMatch(a -> dateOf(a).isBefore(TODAY.minusDays(89))));
    }

    @Test
    void weight_startsNear84AndEndsNear80_withOneDecimal() {
        List<WeightPoint> weights = generator.generate(TODAY).weights();

        assertWithin(weights.getFirst().weightKg(), "83.6", "84.4");
        assertWithin(weights.getLast().weightKg(), "79.6", "80.4");
        assertTrue(weights.stream().allMatch(p -> p.weightKg().scale() == 1));
    }

    @Test
    void bodyFat_hasGapsOfThreeOrFourDays_andPlausibleValues() {
        List<BodyFatPoint> bodyFats = generator.generate(TODAY).bodyFats();

        assertEquals(TODAY.minusDays(89), bodyFats.getFirst().date());
        for (int i = 1; i < bodyFats.size(); i++) {
            long gap = ChronoUnit.DAYS.between(
                    bodyFats.get(i - 1).date(), bodyFats.get(i).date());
            assertTrue(gap == 3 || gap == 4, "gap was " + gap);
        }
        for (BodyFatPoint point : bodyFats) {
            assertWithin(point.bodyFatPercent(), "18.5", "22.5");
            assertEquals(1, point.bodyFatPercent().scale());
        }
    }

    @Test
    void steps_areHigherOnWeekdaysThanWeekends_andWithinLimits() {
        List<StepsPoint> steps = generator.generate(TODAY).steps();

        double weekday = steps.stream()
                .filter(p -> !isWeekend(p.date()))
                .mapToInt(StepsPoint::steps)
                .average()
                .orElseThrow();
        double weekend = steps.stream()
                .filter(p -> isWeekend(p.date()))
                .mapToInt(StepsPoint::steps)
                .average()
                .orElseThrow();

        assertTrue(weekday > weekend, weekday + " vs " + weekend);
        assertTrue(steps.stream().allMatch(p -> p.steps() >= 1 && p.steps() <= 100000));
    }

    @Test
    void strength_happensOnMondayWednesdayFridayOnly_withFullExerciseData() {
        List<ActivityPoint> strength = strength(generator.generate(TODAY));

        assertFalse(strength.isEmpty());
        for (ActivityPoint activity : strength) {
            DayOfWeek day = dateOf(activity).getDayOfWeek();
            assertTrue(day == DayOfWeek.MONDAY || day == DayOfWeek.WEDNESDAY || day == DayOfWeek.FRIDAY);
            assertEquals(17, activity.startedAt().atZone(ZoneOffset.UTC).getHour());
            long minutes = activity.duration().toMinutes();
            assertTrue(minutes >= 55 && minutes <= 70);
            assertEquals("1", activity.details().version());
            List<Exercise> exercises = activity.details().exerciseList();
            assertTrue(exercises.size() >= 3 && exercises.size() <= 5);
            for (Exercise exercise : exercises) {
                assertEquals(3, exercise.targetSets());
                assertNotNull(exercise.targetReps());
                assertNotNull(exercise.repsInReserve());
                assertEquals(3, exercise.workoutSetList().size());
                for (WorkoutSet set : exercise.workoutSetList()) {
                    assertTrue(set.reps() >= 8 && set.reps() <= 10);
                }
            }
        }
    }

    @Test
    void strength_weightsGrowFromTheFirstToTheLastWeek() {
        List<ActivityPoint> strength = strength(generator.generate(TODAY));
        Set<String> names = strength.stream()
                .flatMap(a -> a.details().exerciseList().stream())
                .map(Exercise::name)
                .collect(Collectors.toSet());

        for (String name : names) {
            List<Double> weights = strength.stream()
                    .flatMap(a -> a.details().exerciseList().stream())
                    .filter(e -> e.name().equals(name))
                    .map(e -> e.workoutSetList().getFirst().weight())
                    .toList();
            assertTrue(weights.getLast() > weights.getFirst(), name);
        }
    }

    @Test
    void strength_passesTheBeanValidationOfSession() {
        for (ActivityPoint activity : strength(generator.generate(TODAY))) {
            assertTrue(validator.validate(activity.details()).isEmpty());
        }
    }

    @Test
    void aerobic_isRunningOnTuesdayAndCyclingOnSaturday() {
        List<ActivityPoint> aerobic = generator.generate(TODAY).activities().stream()
                .filter(a -> a.activityType() != ActivityType.WEIGHTS)
                .toList();

        assertFalse(aerobic.isEmpty());
        for (ActivityPoint activity : aerobic) {
            DayOfWeek day = dateOf(activity).getDayOfWeek();
            if (day == DayOfWeek.TUESDAY) {
                assertEquals(ActivityType.RUNNING, activity.activityType());
            } else {
                assertEquals(DayOfWeek.SATURDAY, day);
                assertEquals(ActivityType.CYCLING, activity.activityType());
            }
            long minutes = activity.duration().toMinutes();
            assertTrue(minutes >= 25 && minutes <= 50);
        }
    }

    @Test
    void diet_hasMostDays_oneEntryPerDate_mixedStatusesAndSomeComments() {
        List<DietPoint> diets = generator.generate(TODAY).diets();
        Set<LocalDate> dates = new HashSet<>(diets.stream().map(DietPoint::date).toList());

        assertTrue(diets.size() >= 60 && diets.size() <= 90, "size was " + diets.size());
        assertEquals(diets.size(), dates.size());
        assertTrue(diets.stream().map(DietPoint::status).distinct().count() > 1);
        assertTrue(diets.stream().anyMatch(p -> p.comment() == null));
        assertTrue(diets.stream().anyMatch(p -> p.comment() != null));
    }

    private List<ActivityPoint> strength(DemoData data) {
        return data.activities().stream()
                .filter(a -> a.activityType() == ActivityType.WEIGHTS)
                .toList();
    }

    private LocalDate dateOf(ActivityPoint activity) {
        return activity.startedAt().atZone(ZoneOffset.UTC).toLocalDate();
    }

    private boolean isWeekend(LocalDate date) {
        return date.getDayOfWeek() == DayOfWeek.SATURDAY || date.getDayOfWeek() == DayOfWeek.SUNDAY;
    }

    private void assertWithin(BigDecimal value, String min, String max) {
        assertTrue(
                value.compareTo(new BigDecimal(min)) >= 0 && value.compareTo(new BigDecimal(max)) <= 0,
                value + " not within " + min + " to " + max);
    }
}
