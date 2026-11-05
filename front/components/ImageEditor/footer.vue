<script setup lang="ts">
import { FlipHorizontal2, FlipVertical2, RotateCw } from '@lucide/vue'
import { Button } from '@/components/ui/button'
import type { ImageOperation } from './types'

const tools = [
    {
        label: '旋转',
        icon: RotateCw,
        operation: { type: 'rotation', angle: 90 } as ImageOperation,
    },
    {
        label: '水平翻转',
        icon: FlipHorizontal2,
        operation: { type: 'flip', axis: 'horizontal' } as ImageOperation,
    },
    {
        label: '垂直翻转',
        icon: FlipVertical2,
        operation: { type: 'flip', axis: 'vertical' } as ImageOperation,
    },
]

const emit = defineEmits<{
    operation: [operation: ImageOperation]
}>()
</script>

<template>
    <footer class="flex items-center justify-center border-t border-border bg-card">
        <div class="flex w-full items-stretch justify-start gap-2">
            <Button
                v-for="tool in tools"
                :key="tool.label"
                variant="ghost"
                class="h-16 w-16 flex-none flex-col gap-0 rounded-none text-xs font-normal text-muted-foreground hover:bg-secondary hover:text-foreground sm:text-sm"
                :aria-label="tool.label"
                :title="tool.label"
                @click="emit('operation', tool.operation)"
            >
                <component :is="tool.icon" class="size-5" />
                <span>{{ tool.label }}</span>
            </Button>
        </div>
    </footer>
</template>
