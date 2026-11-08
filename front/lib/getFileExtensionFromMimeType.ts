const getFileExtensionFromMimeType = (mimeType: string) => mimeType.split('/')[1]?.split('+')[0]?.replace('jpeg', 'jpg') || 'img'

export default getFileExtensionFromMimeType
