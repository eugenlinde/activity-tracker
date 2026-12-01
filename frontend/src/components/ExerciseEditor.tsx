import { Button, Input } from 'antd'
import { CloseOutlined, DeleteOutlined, PlusOutlined } from '@ant-design/icons'
import { useLanguage } from '../i18n/LanguageContext'
import { emptyExercise, emptySet, MAX_EXERCISES, MAX_SETS, type ExerciseDraft, type SetDraft } from '../lib/details'

interface Props {
  value: ExerciseDraft[]
  onChange: (value: ExerciseDraft[]) => void
}

export function ExerciseEditor({ value, onChange }: Props) {
  const { t } = useLanguage()
  function updateExercise(index: number, patch: Partial<ExerciseDraft>) {
    onChange(value.map((exercise, i) => (i === index ? { ...exercise, ...patch } : exercise)))
  }

  function removeExercise(index: number) {
    onChange(value.filter((_, i) => i !== index))
  }

  function updateSet(exerciseIndex: number, setIndex: number, patch: Partial<SetDraft>) {
    const sets = value[exerciseIndex].sets.map((set, i) => (i === setIndex ? { ...set, ...patch } : set))
    updateExercise(exerciseIndex, { sets })
  }

  function addSet(exerciseIndex: number) {
    const sets = value[exerciseIndex].sets
    const last = sets[sets.length - 1]
    updateExercise(exerciseIndex, { sets: [...sets, last ? { ...last } : emptySet()] })
  }

  function removeSet(exerciseIndex: number, setIndex: number) {
    updateExercise(exerciseIndex, { sets: value[exerciseIndex].sets.filter((_, i) => i !== setIndex) })
  }

  return (
    <fieldset className="exercise-editor">
      <legend>{t('workouts.exercises.title')}</legend>
      {value.map((exercise, index) => (
        <div key={index} className="exercise-edit">
          <div className="row">
            <Input
              aria-label={t('workouts.editor.name')}
              placeholder={t('workouts.editor.name')}
              value={exercise.name}
              onChange={(e) => updateExercise(index, { name: e.target.value })}
              required
            />
            <Button
              type="text"
              danger
              aria-label={t('workouts.editor.removeExercise')}
              icon={<DeleteOutlined />}
              onClick={() => removeExercise(index)}
            />
          </div>
          <div className="row">
            <Input
              aria-label={t('workouts.editor.targetSets')}
              type="number"
              inputMode="numeric"
              min={1}
              max={12}
              step={1}
              placeholder={t('workouts.editor.targetSetsHint')}
              value={exercise.targetSets}
              onChange={(e) => updateExercise(index, { targetSets: e.target.value })}
            />
            <Input
              aria-label={t('workouts.editor.targetReps')}
              placeholder={t('workouts.editor.targetRepsHint')}
              value={exercise.targetReps}
              onChange={(e) => updateExercise(index, { targetReps: e.target.value })}
            />
            <Input
              aria-label={t('workouts.editor.rir')}
              placeholder={t('workouts.editor.rirHint')}
              value={exercise.repsInReserve}
              onChange={(e) => updateExercise(index, { repsInReserve: e.target.value })}
            />
          </div>
          {exercise.sets.map((set, setIndex) => (
            <div key={setIndex} className="row set-row">
              <span className="set-index">#{setIndex + 1}</span>
              <Input
                aria-label={t('workouts.editor.setWeight', { number: setIndex + 1 })}
                type="number"
                inputMode="decimal"
                min={0}
                step="any"
                placeholder={t('workouts.unit.kg')}
                value={set.weight}
                onChange={(e) => updateSet(index, setIndex, { weight: e.target.value })}
              />
              <Input
                aria-label={t('workouts.editor.setReps', { number: setIndex + 1 })}
                type="number"
                inputMode="numeric"
                min={0}
                step={1}
                placeholder={t('workouts.editor.reps')}
                value={set.reps}
                onChange={(e) => updateSet(index, setIndex, { reps: e.target.value })}
              />
              <Button
                type="text"
                aria-label={t('workouts.editor.removeSet', { number: setIndex + 1 })}
                icon={<CloseOutlined />}
                onClick={() => removeSet(index, setIndex)}
              />
            </div>
          ))}
          <div>
            <Button
              type="link"
              size="small"
              icon={<PlusOutlined />}
              onClick={() => addSet(index)}
              disabled={exercise.sets.length >= MAX_SETS}
            >
              {t('workouts.editor.addSet')}
            </Button>
          </div>
          <Input
            aria-label={t('workouts.editor.comment')}
            placeholder={t('workouts.editor.comment')}
            value={exercise.comment}
            onChange={(e) => updateExercise(index, { comment: e.target.value })}
          />
          <Input
            aria-label={t('workouts.editor.videoUrl')}
            type="url"
            placeholder={t('workouts.editor.videoUrl')}
            value={exercise.videoUrl}
            onChange={(e) => updateExercise(index, { videoUrl: e.target.value })}
          />
        </div>
      ))}
      <div>
        <Button
          icon={<PlusOutlined />}
          onClick={() => onChange([...value, emptyExercise()])}
          disabled={value.length >= MAX_EXERCISES}
        >
          {t('workouts.editor.addExercise')}
        </Button>
      </div>
    </fieldset>
  )
}
