<script setup lang="ts">
import { LoaderCircle } from '@lucide/vue'
import type { Texture } from 'pixi.js'
import { useAsyncState } from '@vueuse/core'
import type { PixiExpose } from '@/components/Pixi.vue'
import type { ImageEditorValue, ImageOperation } from './types'

const modelValue = defineModel<ImageEditorValue>({ required: true })

const pixiRef = ref<PixiExpose>()
const {
    state: texture,
    isLoading,
    error: loadError,
    execute: reloadTexture,
} = useAsyncState<Texture | undefined>(
    async () => {
        const url = modelValue.value.url
        if (!url) throw new Error('图片地址为空')

        const { Assets } = await import('pixi.js')
        return (await Assets.load(url)) as Texture
    },
    undefined,
    {
        immediate: false,
        resetOnExecute: true,
    }
)

const canvasWidth = computed(() => Math.max(pixiRef.value?.width || 0, 1))
const canvasHeight = computed(() => Math.max(pixiRef.value?.height || 0, 1))

const onChange = (value: Partial<ImageEditorValue>) => {
    const operations = value.operations ?? modelValue.value.operations
    modelValue.value = {
        ...modelValue.value,
        ...value,
        operations: [...operations],
    }
}

const currentStep = computed({
    get: () => Math.min(Math.max(modelValue.value.currentStep, 0), modelValue.value.operations.length),
    set: (step: number) =>
        onChange({
            currentStep: Math.min(Math.max(step, 0), modelValue.value.operations.length),
        }),
})

// 根据当前currentStep计算出图片终态
const imageTransform = computed(() =>
    modelValue.value.operations.slice(0, currentStep.value).reduce(
        (transform, operation) => {
            if (operation.type === 'rotation') {
                transform.rotation += operation.angle
            } else if (operation.type === 'flip') {
                transform[operation.axis] *= -1
            }
            return transform
        },
        { rotation: 0, horizontal: 1, vertical: 1 }
    )
)

const imageScale = computed(() => {
    const size = texture.value
    if (!size || canvasWidth.value <= 1 || canvasHeight.value <= 1) return 1

    const quarterTurn = Math.abs(imageTransform.value.rotation % 180) === 90
    const contentWidth = quarterTurn ? size.height : size.width
    const contentHeight = quarterTurn ? size.width : size.height
    const stagePadding = 12

    return Math.min((canvasWidth.value - stagePadding * 2) / contentWidth, (canvasHeight.value - stagePadding * 2) / contentHeight)
})

const addOperation = (operation: ImageOperation) => {
    const operations = modelValue.value.operations.slice(0, currentStep.value)
    operations.push(operation)
    onChange({
        operations,
        currentStep: operations.length,
    })
}

watch(
    () => modelValue.value.url,
    () => {
        void reloadTexture()
    },
    { immediate: true }
)
</script>

<template>
    <section class="overflow-hidden rounded-2xl border border-border bg-card shadow-sm" aria-label="图片编辑器">
        <ImageEditorHeader v-model:current-step="currentStep" :value="modelValue" />

        <div class="image-editor-stage relative h-[clamp(20rem,58vw,34rem)] min-h-80">
            <div class="absolute inset-0">
                <Pixi ref="pixiRef">
                    <pixi-sprite
                        v-if="texture"
                        :key="modelValue.url"
                        :texture="texture"
                        :anchor="0.5"
                        :x="canvasWidth / 2"
                        :y="canvasHeight / 2"
                        :rotation="(imageTransform.rotation * Math.PI) / 180"
                        :scale-x="imageScale * imageTransform.horizontal"
                        :scale-y="imageScale * imageTransform.vertical"
                    />
                </Pixi>
            </div>
            <div v-if="isLoading" class="absolute inset-0 z-10 grid place-items-center bg-[#171a21]/70 text-sm text-white/70" aria-live="polite">
                <span class="flex items-center gap-2">
                    <LoaderCircle class="size-4 animate-spin" />
                    正在加载图片
                </span>
            </div>
            <div v-else-if="loadError" class="absolute inset-0 z-10 grid place-items-center px-6 text-center text-sm text-white/70" role="alert">
                图片加载失败
            </div>
        </div>

        <ImageEditorFooter @operation="addOperation" />
    </section>
</template>

<style scoped>
.image-editor-stage {
    background-color: #20242d;
    background-image:
        linear-gradient(45deg, #2a303b 25%, transparent 25%), linear-gradient(-45deg, #2a303b 25%, transparent 25%),
        linear-gradient(45deg, transparent 75%, #2a303b 75%), linear-gradient(-45deg, transparent 75%, #2a303b 75%);
    background-position:
        0 0,
        0 16px,
        16px -16px,
        -16px 0;
    background-size: 32px 32px;
}
</style>
