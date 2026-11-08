import type { Component } from 'vue'

export enum TaskType {
    TextTranslate = 'text-translate',
    FileImageConvert = 'file-image-convert',
}

export type TaskStatus = 'processing' | 'pending' | 'scheduled' | 'retry' | 'archived' | 'completed'

export type TaskData = {
    type?: TaskType
    status?: TaskStatus
    err?: { message?: string } | string
    data?: Record<string, any>
}

export type TaskRenderComponent = Component<{ data: Record<string, any> }>

export type TaskRenderItem = {
    key: TaskType
    component: TaskRenderComponent
}
