<script setup lang="ts">
import { filesize } from 'filesize'
import { ArrowRight, Download, LoaderCircle } from '@lucide/vue'
import { toast } from 'vue-sonner'
import getFileExtensionFromMimeType from '@/lib/getFileExtensionFromMimeType'

type ImageProcessFileInfo = {
    height: number
    id: string
    mime_type: string
    size: number
    width: number
}

type ImageProcessResultItem = {
    current: ImageProcessFileInfo
    original: ImageProcessFileInfo | null
}

type ImageProcessResultProps = {
    data: {
        files: ImageProcessResultItem[]
    }
}

const props = defineProps<ImageProcessResultProps>()
const { t } = useI18n()
const router = useRouter()
const { createFileShare, downloadFileByShareId } = useMyAppShare()
const isDownloading = ref(false)

const goHome = () => router.push('/')
const getSizeRatio = (item: ImageProcessResultItem) =>
    item.original && item.original.size > 0 ? (item.current.size / item.original.size) * 100 : undefined

const handleDownload = async (item: ImageProcessResultItem, index: number) => {
    if (isDownloading.value) return

    isDownloading.value = true
    try {
        const extension = getFileExtensionFromMimeType(item.current.mime_type)
        const response = await createFileShare({
            files: [{ id: item.current.id, file_name: `image-${Date.now()}.${extension}` }],
            config: { download_nums: 1, expire_time: 10 },
        })
        const shareId = response.data?.id
        if (!shareId) throw new Error('创建下载链接失败')

        await downloadFileByShareId(shareId, item.current.id.slice(0, 20))
    } catch (error) {
        const message = error as { data?: { message?: string }; message?: string }
        toast.error(message.data?.message || message.message || '下载失败')
    } finally {
        isDownloading.value = false
    }
}
</script>

<template>
    <div class="flex flex-col gap-1">
        <header class="mb-2 flex items-center justify-between gap-4 border-b border-black/10 px-1 pb-4">
            <div>
                <h1 class="text-lg font-semibold tracking-tight">{{ t('page.result.imageProcess.title') }}</h1>
                <p class="mt-1 text-sm text-muted-foreground">共处理 {{ props.data.files.length }} 张图片</p>
            </div>
            <Button variant="outline" size="icon" aria-label="返回首页" title="返回首页" @click="goHome">
                <LucideHome class="size-4" />
            </Button>
        </header>

        <section
            v-for="(item, index) in props.data.files"
            :key="item.current.id"
            class="grid grid-cols-[minmax(0,1fr)_auto_minmax(0,1fr)_auto] items-center gap-2 border-b border-black/10 px-1 py-3 last:border-b-0 sm:gap-4"
        >
            <div class="min-w-0">
                <template v-if="item.original">
                    <div class="text-xs font-medium text-foreground/70">原图</div>
                    <div class="truncate text-sm font-medium tabular-nums">{{ filesize(item.original.size) }}</div>
                    <div class="truncate text-xs text-muted-foreground">
                        {{ item.original.width }} × {{ item.original.height }} · {{ item.original.mime_type }}
                    </div>
                </template>
                <template v-else>
                    <div class="text-xs font-medium text-foreground/70">拼接前</div>
                    <div class="truncate text-sm font-medium">多张图片</div>
                    <div class="truncate text-xs text-muted-foreground">已合并为一个结果</div>
                </template>
            </div>

            <ArrowRight class="size-4 text-muted-foreground" aria-hidden="true" />

            <div class="min-w-0">
                <div class="text-xs font-medium text-foreground/70">处理后</div>
                <div class="flex flex-wrap items-center gap-1.5">
                    <span class="truncate text-sm font-medium tabular-nums">{{ filesize(item.current.size) }}</span>
                    <span
                        v-if="getSizeRatio(item) !== undefined"
                        class="rounded px-1.5 py-0.5 text-[10px] font-semibold tabular-nums"
                        :class="
                            item.original && item.current.size > item.original.size
                                ? 'bg-red-100 text-red-700'
                                : item.original && item.current.size < item.original.size
                                  ? 'bg-green-100 text-green-700'
                                  : 'bg-muted text-muted-foreground'
                        "
                    >
                        {{ getSizeRatio(item)?.toFixed(1) }}%
                    </span>
                </div>
                <div class="truncate text-xs text-muted-foreground">
                    {{ item.current.width }} × {{ item.current.height }} · {{ item.current.mime_type }}
                </div>
            </div>

            <Button
                variant="outline"
                size="icon"
                :disabled="isDownloading"
                :aria-label="`下载处理后图片 ${index + 1}`"
                :title="isDownloading ? '准备下载…' : '下载处理后图片'"
                @click="handleDownload(item, index)"
            >
                <LoaderCircle v-if="isDownloading" class="size-4 animate-spin" />
                <Download v-else class="size-4" />
            </Button>
        </section>
    </div>
</template>
