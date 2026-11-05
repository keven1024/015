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

const isJpegTarget = (values: Record<string, any>) =>
    values.convert_enabled && ['jpg', 'jpeg'].includes(String(values.target_ext ?? '').toLowerCase())
</script>

<template>
    <VeeForm v-slot="{ values, validate }">
        <div class="flex max-h-[75vh] flex-col gap-4">
            <div class="flex flex-col gap-1">
                <h2 class="text-lg font-bold">{{ t('page.shareOptions.imageEdit.title') }}</h2>
            </div>

            <div class="flex min-h-0 flex-col gap-4 overflow-y-auto pr-1">
                <section class="flex flex-col gap-3">
                    <div class="flex items-center justify-between gap-3">
                        <h3 class="text-sm font-semibold">{{ t('page.shareOptions.imageEdit.operations.convert') }}</h3>
                        <SwitchField name="convert_enabled" :aria-label="t('page.shareOptions.imageEdit.operations.convert')" />
                    </div>
                    <div v-if="values.convert_enabled" class="flex flex-col gap-2">
                        <Label>{{ t('page.shareOptions.imageEdit.targetFormat') }}</Label>
                        <SelectField
                            name="target_ext"
                            :label="t('page.shareOptions.imageEdit.targetFormat')"
                            :options="[
                                { label: 'JPG', value: 'jpg' },
                                { label: 'JPEG', value: 'jpeg' },
                                { label: 'PNG', value: 'png' },
                                { label: 'GIF', value: 'gif' },
                                { label: 'WEBP', value: 'webp' },
                                { label: 'APNG', value: 'apng' },
                                { label: 'AVIF', value: 'avif' },
                                { label: 'JPEG XL', value: 'jxl' },
                                { label: 'SVG', value: 'svg' },
                                { label: 'BMP', value: 'bmp' },
                                { label: 'TIFF', value: 'tiff' },
                                { label: 'HEIC', value: 'heic' },
                                { label: 'ICO', value: 'ico' },
                            ]"
                        />
                    </div>
                </section>

                <section class="flex flex-col gap-3">
                    <div class="flex items-center justify-between gap-3">
                        <h3 class="text-sm font-semibold">{{ t('page.shareOptions.imageEdit.operations.removeMetadata') }}</h3>
                        <SwitchField name="remove_metadata" :aria-label="t('page.shareOptions.imageEdit.operations.removeMetadata')" />
                    </div>
                </section>

                <section class="flex flex-col gap-3">
                    <div class="flex items-center justify-between gap-3">
                        <h3 class="text-sm font-semibold">{{ t('page.shareOptions.imageEdit.operations.compress') }}</h3>
                        <SwitchField name="compression_enabled" :aria-label="t('page.shareOptions.imageEdit.operations.compress')" />
                    </div>
                    <div v-if="values.compression_enabled" class="flex flex-col gap-3">
                        <div class="flex items-start gap-3">
                            <div class="flex-1">
                                <SwitchField name="lossy_compression" :label="t('page.shareOptions.imageEdit.compression.lossy')" />
                            </div>
                            <div v-if="values.lossy_compression" class="flex-1">
                                <SliderField
                                    name="compression_quality"
                                    :label="t('page.shareOptions.imageEdit.quality')"
                                    :min="1"
                                    :max="100"
                                    rules="required|integer|min_value:1|max_value:100"
                                />
                            </div>
                        </div>
                        <SwitchField
                            name="lossless_compression"
                            :label="t('page.shareOptions.imageEdit.compression.lossless')"
                            :rules="(value: boolean) => !value || !isJpegTarget(values)"
                        />
                    </div>
                </section>

                <section class="flex flex-col gap-3">
                    <div class="flex items-center justify-between gap-3">
                        <h3 class="text-sm font-semibold">{{ t('page.shareOptions.imageEdit.operations.resize') }}</h3>
                        <SwitchField name="resize_enabled" :aria-label="t('page.shareOptions.imageEdit.operations.resize')" />
                    </div>
                    <div v-if="values.resize_enabled" class="grid gap-3 sm:grid-cols-3">
                        <div class="flex flex-col gap-2">
                            <Label>{{ t('page.shareOptions.imageEdit.resizeMode') }}</Label>
                            <SelectField
                                name="resize_mode"
                                :label="t('page.shareOptions.imageEdit.resizeMode')"
                                :options="[
                                    { label: t('page.shareOptions.imageEdit.resizeModes.fixed'), value: 'fixed' },
                                    { label: t('page.shareOptions.imageEdit.resizeModes.percent'), value: 'percent' },
                                ]"
                            />
                        </div>
                        <div v-if="values.resize_mode === 'fixed'" class="flex flex-col gap-2">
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
                            v-if="values.resize_mode === 'fixed'"
                            name="resize_value"
                            type="number"
                            :label="t('page.shareOptions.imageEdit.resizeValue')"
                            min="1"
                            rules="required|integer|min_value:1"
                        />
                        <div v-if="values.resize_mode === 'percent'" class="sm:col-span-2">
                            <SliderField
                                name="resize_percent"
                                :label="t('page.shareOptions.imageEdit.percent')"
                                :min="1"
                                :max="100"
                                rules="required|integer|min_value:1|max_value:100"
                            />
                        </div>
                    </div>
                </section>

                <section class="grid gap-3 sm:grid-cols-2">
                    <div class="flex flex-col gap-2">
                        <Label>{{ t('page.shareOptions.imageEdit.angle') }}</Label>
                        <SelectField
                            name="rotate"
                            :label="t('page.shareOptions.imageEdit.angle')"
                            :options="[
                                { label: t('page.shareOptions.imageEdit.none'), value: 'none' },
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
                                { label: t('page.shareOptions.imageEdit.none'), value: 'none' },
                                { label: t('page.shareOptions.imageEdit.directions.horizontal'), value: 'horizontal' },
                                { label: t('page.shareOptions.imageEdit.directions.vertical'), value: 'vertical' },
                            ]"
                        />
                    </div>
                </section>

                <section class="flex flex-col gap-3">
                    <div class="flex items-center justify-between gap-3">
                        <h3 class="text-sm font-semibold">{{ t('page.shareOptions.imageEdit.operations.grayscale') }}</h3>
                        <SwitchField name="grayscale" :aria-label="t('page.shareOptions.imageEdit.operations.grayscale')" />
                    </div>
                </section>

                <section class="flex flex-col gap-3" v-if="file.length > 1">
                    <div class="flex items-center justify-between gap-3">
                        <h3 class="text-sm font-semibold">{{ t('page.shareOptions.imageEdit.operations.append') }}</h3>
                        <SwitchField name="append_enabled" :aria-label="t('page.shareOptions.imageEdit.operations.append')" />
                    </div>
                    <div v-if="values.append_enabled" class="flex flex-col gap-2">
                        <Label>{{ t('page.shareOptions.imageEdit.direction') }}</Label>
                        <SelectField
                            name="append"
                            :label="t('page.shareOptions.imageEdit.direction')"
                            :options="[
                                { label: t('page.shareOptions.imageEdit.directions.horizontal'), value: 'horizontal' },
                                { label: t('page.shareOptions.imageEdit.directions.vertical'), value: 'vertical' },
                            ]"
                        />
                    </div>
                </section>
            </div>

            <FormButton
                @click="
                    async () => {
                        const { valid } = await validate()
                        if (!valid) return
                        props.onFileHandle({ type: 'file-image-convert', config: values })
                        props.hide()
                    }
                "
            >
                {{ t('btn.submit') }}
            </FormButton>
        </div>
    </VeeForm>
</template>
