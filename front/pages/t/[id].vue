<script setup lang="ts">
import { useQuery } from '@tanstack/vue-query'
import ImageProcessResult from '@/components/Result/ImageProcessResult.vue'
import TextTranslateResult from '@/components/Result/TextTranslateResult.vue'
import { Skeleton } from '@/components/ui/skeleton'
import { ArrowLeft, RefreshCw } from '@lucide/vue'
import { toast } from 'vue-sonner'

type TaskData = {
    type?: string
    status?: string
    err?: { message?: string } | string
    data?: Record<string, any>
}

const inProgressStatuses = new Set(['pending', 'processing', 'scheduled', 'active'])
const isInProgress = (status?: string) => Boolean(status && inProgressStatuses.has(status))
const getErrorMessage = (error?: TaskData['err']) => (typeof error === 'string' ? error : error?.message)

const route = useRoute()
const id = computed(() => String(route.params.id ?? ''))

const { data, isLoading, isError, isFetching, refetch } = useQuery({
    queryKey: computed(() => ['task', id.value]),
    enabled: computed(() => Boolean(id.value)),
    queryFn: async () => {
        const response = await $fetch<{ code: number; data: TaskData }>(`/api/task/${encodeURIComponent(id.value)}`)
        return response.data
    },
    refetchInterval: (query) => (isInProgress(query.state.data?.status) ? 3000 : false),
    retry: false,
})

const taskList = [
    { key: 'text-translate', component: TextTranslateResult },
    { key: 'file-image-convert', component: ImageProcessResult },
]

const taskKey = computed(() => data.value?.type)
const renderComponent = computed(() => taskList.find(({ key }) => key === taskKey.value)?.component)
const isLoadingTask = computed(() => isLoading.value || isInProgress(data.value?.status))
const taskErrorMessage = computed(() => {
    if (isError.value || !data.value) return '任务不存在或已过期'
    return getErrorMessage(data.value.err)
})

const router = useRouter()
const goBack = () => router.back()

watch(
    () => getErrorMessage(data.value?.err),
    (message) => {
        if (message) toast.error(message)
    },
    { immediate: true }
)
</script>

<template>
    <BaseCard class="my-5 overflow-hidden">
        <div v-if="isLoadingTask" class="flex flex-col gap-3" aria-busy="true" aria-live="polite">
            <Skeleton class="h-7 w-40 rounded-md" />
            <Skeleton class="h-36 w-full rounded-xl" />
        </div>

        <component v-else-if="renderComponent && !!data?.data" :is="renderComponent" :data="data.data" />
        <div v-else class="flex flex-col items-center gap-4 py-8 text-center">
            <p class="text-sm">{{ taskErrorMessage ?? '出错了' }}</p>
            <div class="flex flex-wrap justify-center gap-2">
                <Button variant="outline" @click="goBack">
                    <ArrowLeft class="size-4" />
                    返回
                </Button>
                <Button :disabled="isFetching" @click="refetch()">
                    <RefreshCw class="size-4" :class="{ 'animate-spin': isFetching }" />
                    刷新
                </Button>
            </div>
        </div>
    </BaseCard>
</template>
