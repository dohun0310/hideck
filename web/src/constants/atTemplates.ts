import { t } from '../i18n'

export type ATTemplateItem = {
  label: string
  value: string
}

export type ATTemplateGroup = {
  label: string
  items: ATTemplateItem[]
}

// Resolve labels on read so changing locales does not recreate the command values.
function templateItem(key: string, value: string): ATTemplateItem {
  return { get label() { return `${t(`commandCenter.atTemplates.items.${key}`)} (${value})` }, value }
}

function templateGroup(key: string, items: ATTemplateItem[]): ATTemplateGroup {
  return { get label() { return t(`commandCenter.atTemplates.groups.${key}`) }, items }
}

export const AT_TEMPLATES: ATTemplateGroup[] = [
  templateGroup('basic', [
    templateItem('connectivity', 'AT'),
    templateItem('moduleInfo', 'ATI'),
    { label: 'IMEI (AT+CGSN)', value: 'AT+CGSN' },
    { label: 'ICCID (AT+QCCID)', value: 'AT+QCCID' },
    { label: 'IMSI (AT+CIMI)', value: 'AT+CIMI' },
    templateItem('signal', 'AT+CSQ'),
    templateItem('operator', 'AT+COPS?'),
    templateItem('networkMode', 'AT+QNWINFO'),
    templateItem('registration', 'AT+CREG?'),
    templateItem('firmware', 'AT+CGMR'),
    { label: 'APN (AT+CGDCONT?)', value: 'AT+CGDCONT?' },
    templateItem('allSignals', 'AT+QENG="servingcell"')
  ]),
  templateGroup('network', [
    templateItem('airplaneOn', 'AT+CFUN=0'),
    templateItem('airplaneOff', 'AT+CFUN=1'),
    templateItem('restartModule', 'AT+CFUN=1,1'),
    templateItem('attachState', 'AT+CGATT?'),
    templateItem('detach', 'AT+CGATT=0'),
    templateItem('attach', 'AT+CGATT=1')
  ]),
  templateGroup('roaming', [
    templateItem('disableRoaming', 'AT+QCFG="roamservice",1,1'),
    templateItem('restoreAuto', 'AT+QCFG="roamservice",255,1')
  ]),
  templateGroup('usbnet', [
    templateItem('queryMode', 'AT+QCFG="usbnet"?'),
    templateItem('setQmi', 'AT+QCFG="usbnet",0'),
    templateItem('setEcm', 'AT+QCFG="usbnet",1')
  ]),
  templateGroup('sms', [
    templateItem('listSms', 'AT+CMGL=4'),
    templateItem('readSmsExample', 'AT+CMGR=1'),
    templateItem('deleteAllSms', 'AT+CMGD=1,4'),
    templateItem('ussdExample', 'AT+CUSD=1,"*100#",15')
  ])
]
