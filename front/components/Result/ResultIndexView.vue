<script lang="ts" setup>
import type { filehandleData, handleKey, texthandleData } from './types'

const props = defineProps<{
    data: filehandleData | texthandleData
}>()

type ResultData = filehandleData | texthandleData
type ResultHandle = (data: ResultData) => void | Promise<void>
type ResultItem = { key: handleKey; handle: ResultHandle }

const router = useRouter()
const { createFileShare, createTextShare } = useMyAppShare()

const handleShare: ResultHandle = async (data) => {
    const { config } = data || {}
    let response: Awaited<ReturnType<typeof createFileShare>>
    if ('files' in data) {
        const { files } = data || {}
        response = await createFileShare({
            files: files.map(({ id, file }) => ({ id, file_name: file.name })),
            config: config as any,
        })
    } else {
        const { text } = data || {}
        response = await createTextShare({ text, config })
    }
    const id = response.data?.id
    if (!id) throw new Error('Failed to create share')

    await router.push(`/s/manage/${id}`)
}

const handleImageProcess: ResultHandle = async (data) => {
    if (!('files' in data)) return

    const response = await $fetch<{ data?: { id?: string } }>('/api/task/file-image-convert', {
        method: 'POST',
        body: {
            file_ids: data.files.map(({ id }) => id),
            config: data.config,
        },
    })
    const id = response.data?.id
    if (!id) throw new Error('Failed to create image processing task')

    await router.push(`/t/${encodeURIComponent(id)}`)
}

const handleList: ResultItem[] = [
    { handle: handleShare, key: 'file-share' },
    { handle: handleShare, key: 'text-share' },
    { handle: handleImageProcess, key: 'file-image-convert' },
]

const activeHandle = computed(() => {
    return handleList.find((item) => item.key === props?.data?.handle_type)
})

onMounted(() => {
    activeHandle.value?.handle?.(props.data)
})
</script>
<template></template>
