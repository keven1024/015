<script setup lang="ts">
import InputField from '../Field/InputField.vue'
import SelectField from '../Field/SelectField.vue'
import SliderField from '../Field/SliderField.vue'
import SwitchField from '../Field/SwitchField.vue'
import FormButton from '../Field/FormButton.vue'
import type { FileShareHandleProps } from './types'

const { t } = useI18n()

const props = defineProps<{
    hide: () => void
    file: File[]
    onFileHandle: (props: FileShareHandleProps) => void
}>()

const defaultValue = {
    target_ext: undefined,
    quality: 80,
    resize_mode: undefined,
    resize_by: 'width',
    resize_value: 1280,
    resize_percent: 50,
    crop_mode: undefined,
    crop_width: 800,
    crop_height: 800,
    rotate: undefined,
    flip: undefined,
    grayscale: false,
    append: undefined,
}

const handleSubmit = (values: Record<string, any>) => {
    if (values.append !== undefined && props.file.length < 2) return
    props.onFileHandle({ type: 'file-image-edit', config: values })
    props.hide()
}
</script>

<template>
    <VeeForm v-slot="{ values }" :initialValues="defaultValue">
        <div class="flex max-h-[75vh] flex-col gap-4">
            <div class="flex flex-col gap-1">
                <h2 class="text-lg font-bold">{{ t('page.shareOptions.imageEdit.title') }}</h2>
            </div>

            <div class="flex min-h-0 flex-col gap-4 overflow-y-auto pr-1">
                <section class="flex flex-col gap-3">
                    <h3 class="text-sm font-semibold">{{ t('page.shareOptions.imageEdit.operations.convert') }}</h3>
                    <div class="grid gap-3 sm:grid-cols-2">
                        <div class="flex flex-col gap-2">
                            <Label>{{ t('page.shareOptions.imageEdit.targetFormat') }}</Label>
                            <SelectField
                                name="target_ext"
                                :label="t('page.shareOptions.imageEdit.targetFormat')"
                                :options="[
                                    { label: t('page.shareOptions.imageEdit.none'), value: undefined },
                                    { label: 'JPG', value: 'jpg' },
                                    { label: 'PNG', value: 'png' },
                                    { label: 'WEBP', value: 'webp' },
                                ]"
                            />
                        </div>
                        <InputField
                            v-if="['jpg', 'webp'].includes(String(values.target_ext))"
                            name="quality"
                            type="number"
                            :label="t('page.shareOptions.imageEdit.quality')"
                            :description="t('page.shareOptions.imageEdit.qualityHint')"
                            min="1"
                            max="100"
                            rules="required|integer|min_value:1|max_value:100"
                        />
                    </div>
                </section>

                <section class="flex flex-col gap-3">
                    <h3 class="text-sm font-semibold">{{ t('page.shareOptions.imageEdit.operations.resize') }}</h3>
                    <div class="flex flex-col gap-2">
                        <Label>{{ t('page.shareOptions.imageEdit.resizeMode') }}</Label>
                        <SelectField
                            name="resize_mode"
                            :label="t('page.shareOptions.imageEdit.resizeMode')"
                            :options="[
                                { label: t('page.shareOptions.imageEdit.none'), value: undefined },
                                { label: t('page.shareOptions.imageEdit.resizeModes.fixed'), value: 'fixed' },
                                { label: t('page.shareOptions.imageEdit.resizeModes.percent'), value: 'percent' },
                            ]"
                        />
                    </div>
                    <div v-if="values.resize_mode === 'fixed'" class="grid gap-3 sm:grid-cols-2">
                        <div class="flex flex-col gap-2">
                            <Label>{{ t('page.shareOptions.imageEdit.resizeBy') }}</Label>
                            <SelectField
                                name="resize_by"
                                :label="t('page.shareOptions.imageEdit.resizeBy')"
                                :options="[
                                    { label: t('page.shareOptions.imageEdit.resizeByOptions.width'), value: 'width' },
                                    { label: t('page.shareOptions.imageEdit.resizeByOptions.height'), value: 'height' },
                                ]"
                            />
                        </div>
                        <InputField
                            name="resize_value"
                            type="number"
                            :label="t('page.shareOptions.imageEdit.resizeValue')"
                            min="1"
                            rules="required|integer|min_value:1"
                        />
                    </div>
                    <SliderField
                        v-else-if="values.resize_mode === 'percent'"
                        name="resize_percent"
                        :label="t('page.shareOptions.imageEdit.percent')"
                        :min="1"
                        :max="100"
                        rules="required|integer|min_value:1|max_value:100"
                    />
                </section>

                <section class="grid gap-3 sm:grid-cols-2">
                    <div class="flex flex-col gap-2">
                        <Label>{{ t('page.shareOptions.imageEdit.angle') }}</Label>
                        <SelectField
                            name="rotate"
                            :label="t('page.shareOptions.imageEdit.angle')"
                            :options="[
                                { label: t('page.shareOptions.imageEdit.none'), value: undefined },
                                { label: t('page.shareOptions.imageEdit.angles.90'), value: 90 },
                                { label: t('page.shareOptions.imageEdit.angles.180'), value: 180 },
                                { label: t('page.shareOptions.imageEdit.angles.270'), value: 270 },
                            ]"
                        />
                    </div>
                    <div class="flex flex-col gap-2">
                        <Label>{{ t('page.shareOptions.imageEdit.direction') }}</Label>
                        <SelectField
                            name="flip"
                            :label="t('page.shareOptions.imageEdit.direction')"
                            :options="[
                                { label: t('page.shareOptions.imageEdit.none'), value: undefined },
                                { label: t('page.shareOptions.imageEdit.directions.horizontal'), value: 'horizontal' },
                                { label: t('page.shareOptions.imageEdit.directions.vertical'), value: 'vertical' },
                            ]"
                        />
                    </div>
                </section>

                <section class="flex flex-col gap-3">
                    <h3 class="text-sm font-semibold">{{ t('page.shareOptions.imageEdit.operations.grayscale') }}</h3>
                    <SwitchField name="grayscale" :label="t('page.shareOptions.imageEdit.grayscaleHint')" />
                </section>

                <section class="flex flex-col gap-3" v-if="file.length > 1">
                    <h3 class="text-sm font-semibold">{{ t('page.shareOptions.imageEdit.operations.append') }}</h3>
                    <div class="flex flex-col gap-2">
                        <Label>{{ t('page.shareOptions.imageEdit.direction') }}</Label>
                        <SelectField
                            name="append"
                            :label="t('page.shareOptions.imageEdit.direction')"
                            :options="[
                                { label: t('page.shareOptions.imageEdit.none'), value: undefined },
                                { label: t('page.shareOptions.imageEdit.directions.horizontal'), value: 'horizontal' },
                                { label: t('page.shareOptions.imageEdit.directions.vertical'), value: 'vertical' },
                            ]"
                        />
                    </div>
                </section>
            </div>

            <FormButton @click="async () => handleSubmit(values)">
                {{ t('btn.submit') }}
            </FormButton>
        </div>
    </VeeForm>
</template>
