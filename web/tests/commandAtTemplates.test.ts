import assert from 'node:assert/strict'
import test from 'node:test'
import { AT_TEMPLATES } from '../src/constants/atTemplates'
import { locale, setLocale } from '../src/i18n'

const commandValues = [
  'AT',
  'ATI',
  'AT+CGSN',
  'AT+QCCID',
  'AT+CIMI',
  'AT+CSQ',
  'AT+COPS?',
  'AT+QNWINFO',
  'AT+CREG?',
  'AT+CGMR',
  'AT+CGDCONT?',
  'AT+QENG="servingcell"',
  'AT+CFUN=0',
  'AT+CFUN=1',
  'AT+CFUN=1,1',
  'AT+CGATT?',
  'AT+CGATT=0',
  'AT+CGATT=1',
  'AT+QCFG="roamservice",1,1',
  'AT+QCFG="roamservice",255,1',
  'AT+QCFG="usbnet"?',
  'AT+QCFG="usbnet",0',
  'AT+QCFG="usbnet",1',
  'AT+CMGL=4',
  'AT+CMGR=1',
  'AT+CMGD=1,4',
  'AT+CUSD=1,"*100#",15',
]

test('AT template labels follow the active locale without changing the command values', () => {
  const previous = locale.value
  try {
    setLocale('en')
    assert.equal(AT_TEMPLATES[0].label, 'Basics')
    assert.equal(AT_TEMPLATES[0].items[0].label, 'Connectivity (AT)')
    assert.deepEqual(AT_TEMPLATES.flatMap((group) => group.items.map((item) => item.value)), commandValues)

    setLocale('ko')
    assert.equal(AT_TEMPLATES[0].label, '기본')
    assert.equal(AT_TEMPLATES[0].items[0].label, '연결 확인 (AT)')
    assert.deepEqual(AT_TEMPLATES.flatMap((group) => group.items.map((item) => item.value)), commandValues)
  } finally {
    setLocale(previous)
  }
})