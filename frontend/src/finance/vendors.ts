const VENDOR_NAMES_BY_DOMAIN: Record<string, string> = {
  '4imprint.com': '4imprint',
  'adafruit.com': 'Adafruit',
  'amazon.com': 'Amazon',
  'andymark.com': 'AndyMark',
  'arduino.cc': 'Arduino',
  'customink.com': 'Custom Ink',
  'digikey.com': 'DigiKey Electronics',
  'easyeda.com': 'EasyEDA',
  'edmundoptics.com': 'Edmund Optics',
  'formlabs.com': 'Formlabs',
  'harborfreight.com': 'Harbor Freight',
  'homedepot.com': 'Home Depot',
  'jlcpcb.com': 'JLCPCB',
  'mcmaster.com': 'McMaster-Carr',
  'misumi-ec.com': 'Misumi',
  'mouser.com': 'Mouser Electronics',
  'omc-stepperonline.com': 'StepperOnline',
  'pololu.com': 'Pololu',
  'prolabs.com': 'Prolabs',
  'protolabs.com': 'Protolabs',
  'sendcutsend.com': 'SendCutSend',
  'servocity.com': 'ServoCity',
  'sparkfun.com': 'Sparkfun',
  'stickermule.com': 'Sticker Mule',
  'uline.com': 'ULINE',
  'usplastic.com': 'US Plastics',
  'vevor.com': 'Vevor',
  'vexrobotics.com': 'Vex Robotics',
  'vistaprint.com': 'Vistaprint',
  'waveshare.com': 'WaveShare',
}

export const VENDOR_NAMES = Object.values(VENDOR_NAMES_BY_DOMAIN).sort((a, b) => a.localeCompare(b))

export function vendorFromProductUrl(productUrl: string): string {
  if (!URL.canParse(productUrl)) return ''
  const hostname = new URL(productUrl).hostname
  const domain = Object.keys(VENDOR_NAMES_BY_DOMAIN).find((d) => hostname === d || hostname.endsWith(`.${d}`))
  return domain ? VENDOR_NAMES_BY_DOMAIN[domain]! : hostname.replace(/^www\./, '')
}
