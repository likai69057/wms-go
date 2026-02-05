/**
 * 扫码反馈工具 - 语音和震动
 */

// 语音合成实例
let speechSynthesis: SpeechSynthesis | null = null

/**
 * 初始化语音合成
 */
export function initSpeech(): void {
  if ('speechSynthesis' in window) {
    speechSynthesis = window.speechSynthesis
  }
}

/**
 * 语音播报
 */
export function speak(text: string, lang: string = 'zh-CN'): void {
  if (!speechSynthesis) {
    console.warn('Speech synthesis not supported')
    return
  }

  // 取消之前的语音
  speechSynthesis.cancel()

  const utterance = new SpeechSynthesisUtterance(text)
  utterance.lang = lang
  utterance.rate = 1.2 // 语速
  utterance.pitch = 1 // 音调
  utterance.volume = 1 // 音量

  speechSynthesis.speak(utterance)
}

/**
 * 震动反馈
 */
export function vibrate(pattern: number | number[] = 100): void {
  if ('vibrate' in navigator) {
    navigator.vibrate(pattern)
  }
}

/**
 * 扫码成功反馈
 */
export function scanSuccess(message?: string): void {
  // 短震动
  vibrate(100)
  
  // 语音提示
  if (message) {
    speak(message)
  } else {
    speak('扫码成功')
  }
}

/**
 * 扫码失败反馈
 */
export function scanError(message?: string): void {
  // 长震动
  vibrate([100, 50, 100])
  
  // 语音提示
  if (message) {
    speak(message)
  } else {
    speak('扫码失败')
  }
}

/**
 * 警告反馈
 */
export function warning(message?: string): void {
  // 连续短震动
  vibrate([50, 50, 50, 50, 50])
  
  if (message) {
    speak(message)
  }
}

/**
 * 播放提示音
 */
export function playSound(type: 'success' | 'error' | 'warning'): void {
  const audioContext = new (window.AudioContext || (window as unknown as { webkitAudioContext: typeof AudioContext }).webkitAudioContext)()
  const oscillator = audioContext.createOscillator()
  const gainNode = audioContext.createGain()

  oscillator.connect(gainNode)
  gainNode.connect(audioContext.destination)

  switch (type) {
    case 'success':
      oscillator.frequency.value = 800
      oscillator.type = 'sine'
      gainNode.gain.value = 0.3
      break
    case 'error':
      oscillator.frequency.value = 300
      oscillator.type = 'square'
      gainNode.gain.value = 0.2
      break
    case 'warning':
      oscillator.frequency.value = 500
      oscillator.type = 'triangle'
      gainNode.gain.value = 0.25
      break
  }

  oscillator.start()
  oscillator.stop(audioContext.currentTime + 0.15)
}
