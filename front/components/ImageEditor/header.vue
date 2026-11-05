<script setup lang="ts">
import { Redo2, Undo2 } from '@lucide/vue'
import { Button } from '@/components/ui/button'
import type { ImageEditorValue } from './types'

const props = defineProps<{
    value: ImageEditorValue
    currentStep: number
}>()

const emit = defineEmits<{
    'update:currentStep': [step: number]
}>()

const canUndo = computed(() => props.currentStep > 0)
const canRedo = computed(() => props.currentStep < props.value.operations.length)

const undo = () => {
    if (canUndo.value) emit('update:currentStep', props.currentStep - 1)
}

const redo = () => {
    if (canRedo.value) emit('update:currentStep', props.currentStep + 1)
}
</script>

<template>
    <header class="flex min-h-14 items-center justify-between gap-4 border-b border-border px-4 sm:px-5">
        <div class="flex items-center gap-2">
            <span class="text-sm font-medium text-foreground">图片编辑</span>
            <span class="text-xs text-muted-foreground">{{ currentStep }} / {{ value.operations.length }} 个操作</span>
        </div>
        <div class="flex items-center gap-1">
            <Button size="icon" variant="ghost" class="text-muted-foreground" :disabled="!canUndo" aria-label="撤销" title="撤销" @click="undo">
                <Undo2 class="size-4" />
            </Button>
            <Button size="icon" variant="ghost" class="text-muted-foreground" :disabled="!canRedo" aria-label="重做" title="重做" @click="redo">
                <Redo2 class="size-4" />
            </Button>
        </div>
    </header>
</template>
