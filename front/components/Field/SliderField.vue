<script setup lang="ts">
import { Label } from '@/components/ui/label'
import { SliderRange, SliderRoot, SliderThumb, SliderTrack } from 'reka-ui'
import type { RuleExpression } from 'vee-validate'

const props = withDefaults(
    defineProps<{
        name: string
        label?: string
        min?: number
        max?: number
        step?: number
        rules?: RuleExpression<number>
    }>(),
    {
        min: 0,
        max: 100,
        step: 1,
    }
)

const { value, errorMessage } = useField<number>(props.name, props.rules)
const sliderValue = computed({
    get: () => [Number(value.value ?? props.min)],
    set: (nextValue: number[]) => {
        value.value = nextValue[0] ?? props.min
    },
})
</script>

<template>
    <div class="flex flex-col gap-2">
        <div class="flex items-center justify-between gap-3">
            <Label v-if="props.label">{{ props.label }}</Label>
            <span class="text-sm tabular-nums text-muted-foreground">{{ sliderValue[0] }}%</span>
        </div>
        <SliderRoot
            v-model="sliderValue"
            :min="props.min"
            :max="props.max"
            :step="props.step"
            :aria-invalid="!!errorMessage || undefined"
            data-vaul-no-drag
            class="relative flex h-5 w-full touch-none items-center select-none"
        >
            <SliderTrack class="relative h-2 w-full grow overflow-hidden rounded-full bg-primary/15">
                <SliderRange class="absolute h-full bg-primary" />
            </SliderTrack>
            <SliderThumb
                class="block size-5 rounded-full border-2 border-primary bg-background shadow-sm outline-none transition-colors focus-visible:ring-2 focus-visible:ring-ring/50"
            />
        </SliderRoot>
        <p v-if="errorMessage" class="text-xs text-destructive">{{ errorMessage }}</p>
    </div>
</template>
