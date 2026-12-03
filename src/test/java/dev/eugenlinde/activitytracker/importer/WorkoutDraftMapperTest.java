package dev.eugenlinde.activitytracker.importer;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertNull;

import dev.eugenlinde.activitytracker.activity.model.Exercise;
import dev.eugenlinde.activitytracker.activity.model.Session;
import dev.eugenlinde.activitytracker.activity.model.WorkoutSet;
import java.util.List;
import org.junit.jupiter.api.Test;

class WorkoutDraftMapperTest {

    @Test
    void toSession_expandsOneWeightAndARepsListIntoSets() {
        WorkoutDraft draft = new WorkoutDraft(
                "Nädal 1 / Treening 1",
                List.of(
                        new WorkoutDraft.DraftExercise("Kükk", "5-8", 100.0, "1-2", List.of(8, 7, 6), "raske", null),
                        new WorkoutDraft.DraftExercise(
                                "Lõuatõmbed", null, 0.0, null, List.of(10), null, "https://example.com/v")));

        Session session = WorkoutDraftMapper.toSession(draft);

        assertEquals(
                new Session(
                        "1",
                        List.of(
                                new Exercise(
                                        "Kükk",
                                        "5-8",
                                        "1-2",
                                        null,
                                        "raske",
                                        null,
                                        List.of(
                                                new WorkoutSet(100.0, 8),
                                                new WorkoutSet(100.0, 7),
                                                new WorkoutSet(100.0, 6))),
                                new Exercise(
                                        "Lõuatõmbed",
                                        null,
                                        null,
                                        null,
                                        null,
                                        "https://example.com/v",
                                        List.of(new WorkoutSet(0.0, 10))))),
                session);
    }

    @Test
    void toSession_leavesTargetSetsEmpty() {
        WorkoutDraft draft = new WorkoutDraft(
                "x", List.of(new WorkoutDraft.DraftExercise("Kükk", "5-8", 100.0, "1-2", List.of(8), null, null)));

        assertNull(WorkoutDraftMapper.toSession(draft).exerciseList().getFirst().targetSets());
    }

    @Test
    void toSession_missingWeight_staysMissingOnEverySet() {
        WorkoutDraft draft = new WorkoutDraft(
                "x", List.of(new WorkoutDraft.DraftExercise("Plank", null, null, null, List.of(60, 45), null, null)));

        assertEquals(
                List.of(new WorkoutSet(null, 60), new WorkoutSet(null, 45)),
                WorkoutDraftMapper.toSession(draft).exerciseList().getFirst().workoutSetList());
    }
}
