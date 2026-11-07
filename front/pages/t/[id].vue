<script setup lang="ts">
import { useQuery } from '@tanstack/vue-query'
import ImageProcessResult from '@/components/Result/ImageProcessResult.vue'
import TextTranslateResult from '@/components/Result/TextTranslateResult.vue'
import { Skeleton } from '@/components/ui/skeleton'

type TaskData = Record<string, any> & {
    type?: string
}

const route = useRoute()
const id = computed(() => String(route.params.id ?? ''))

const { data, isLoading, isError } = useQuery({
    queryKey: computed(() => ['task', id.value]),
    enabled: computed(() => Boolean(id.value)),
    queryFn: async () => {
        const response = await $fetch<{ code: number; data: TaskData }>(`/api/task/${encodeURIComponent(id.value)}`)
        return response.data
    },
    retry: false,
})

const taskList = [
    { key: 'text-translate', component: TextTranslateResult },
    { key: 'file-image-convert', component: ImageProcessResult },
]

const taskKey = computed(() => data.value?.type)
const renderComponent = computed(() => taskList.find(({ key }) => key === taskKey.value)?.component)
</script>

<template>
    <BaseCard class="my-5 overflow-hidden">
        <div v-if="isLoading" class="flex flex-col gap-3" aria-busy="true" aria-live="polite">
            <Skeleton class="h-7 w-40 rounded-md" />
            <Skeleton class="h-36 w-full rounded-xl" />
        </div>
        <div v-else-if="isError || !data" class="py-8 text-center text-sm opacity-60">任务不存在或已过期</div>
        <component v-else-if="renderComponent" :is="renderComponent" :data="data" />
        <div v-else class="py-8 text-center text-sm opacity-60">暂无此任务类型的结果页面</div>
    </BaseCard>
</template>
