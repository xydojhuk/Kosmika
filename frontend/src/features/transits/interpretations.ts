import type { Language } from '../../locales';
import type { aspects, Interval } from './types';

type Aspect = typeof aspects[number];
type Interpretation = { short: string; detailed?: string };
type Translation = Record<Language, Interpretation>;

const general: Record<Aspect, Translation> = {
  conjunction: {
    ru: {
      short: 'Две темы сходятся в одной точке. Присмотритесь к тому, что сейчас чаще всего занимает ваши мысли.',
      detailed: 'У соединения бывает разный характер: новый импульс может как поддержать привычное занятие, так и потеснить его. Попробуйте на несколько дней освободить место для одного начинания и посмотрите, к чему захочется вернуться.',
    },
    en: {
      short: 'Two themes come into focus together. Notice what keeps drawing your attention back.',
      detailed: 'A new impulse can give a familiar pursuit fresh energy or crowd it out. Clear a little space for one new undertaking for a few days, then see what you want to return to.',
    },
  },
  sextile: {
    ru: { short: 'Возможность может начаться с небольшого контакта. Напишите тому, с кем давно хотели обсудить идею.' },
    en: { short: 'A small opening can come from making contact. Reach out to someone you’ve wanted to share an idea with.' },
  },
  square: {
    ru: {
      short: 'Два важных дела могут требовать внимания одновременно. Решите, какое из них стоит сделать первым.',
      detailed: 'Если один и тот же шаг снова вызывает сопротивление, уточните, что именно мешает: срок, объём работы или чужое ожидание. Измените одно условие и проверьте, стало ли проще двигаться дальше.',
    },
    en: {
      short: 'Two priorities may compete for your attention. Choose which one deserves the first turn.',
      detailed: 'If you keep getting stuck at the same step, look at the deadline, the scope of the work and what others expect. Change one condition and see whether the next step feels easier.',
    },
  },
  trine: {
    ru: { short: 'То, что даётся легко, можно не заметить. Вспомните, какой навык уже помогает вам, и примените его в новом деле.' },
    en: { short: 'It’s easy to overlook what comes naturally. Pick a skill you already rely on and try it on a new task.' },
  },
  opposition: {
    ru: {
      short: 'Чужая точка зрения может яснее показать вашу собственную. Дайте обеим сторонам время высказаться.',
      detailed: 'Попробуйте по очереди сформулировать, что важно каждой стороне. Там, где желания кажутся несовместимыми, иногда достаточно договориться о том, как разделить время или ответственность.',
    },
    en: {
      short: 'Someone else’s perspective may bring your own into sharper focus. Give both sides a chance to speak.',
      detailed: 'Take a turn describing what matters to each side. Where two wishes seem incompatible, agreeing on how to share time or responsibility may be enough.',
    },
  },
};

const individual: Partial<Record<`${string}:${Aspect}:${string}`, Translation>> = {
  'saturn:conjunction:saturn': {
    ru: {
      short: 'Возвращение Сатурна — повод пересмотреть давние обязательства. Какие из них вы выбрали бы сегодня?',
      detailed: 'Разберите одну роль, которую вы взяли на себя несколько лет назад. Что она позволила построить и сколько времени требует теперь? Решите, что стоит закрепить, а о чём пора договориться заново.',
    },
    en: {
      short: 'A Saturn return invites a review of long-standing commitments. Which ones would you choose today?',
      detailed: 'Look at a role you took on several years ago. What has it helped you build, and how much time does it take now? Decide what to keep in place and which terms to renegotiate.',
    },
  },
  'jupiter:trine:sun': {
    ru: {
      short: 'Попробуйте дать своей работе более широкую аудиторию. Начните с того, чем вам особенно хочется поделиться.',
      detailed: 'Выберите один результат, которым гордитесь, и покажите его за пределами привычного круга. По вопросам слушателей будет легче понять, какую часть замысла стоит развить.',
    },
    en: {
      short: 'Consider giving your work a wider audience. Start with something you’re excited to share.',
      detailed: 'Choose a piece of work you’re proud of and show it outside your usual circle. The questions people ask may point to the part of the idea worth developing next.',
    },
  },
  'mars:square:moon': {
    ru: {
      short: 'Порыв действовать может столкнуться с потребностью в покое. Перед резким ответом сделайте паузу.',
      detailed: 'Если домашняя мелочь вызывает сильное раздражение, попробуйте сначала назвать свою потребность: тишина, помощь или немного времени наедине. Так будет проще превратить претензию в конкретную просьбу.',
    },
    en: {
      short: 'The urge to act may clash with a need for quiet. Pause before giving a sharp reply.',
      detailed: 'If a small domestic frustration stirs a strong reaction, name what you need first: quiet, help or some time alone. That can make it easier to turn a complaint into a specific request.',
    },
  },
  'venus:sextile:moon': {
    ru: {
      short: 'Простой знак внимания может сделать встречу теплее. Вспомните, что радует вас обоих.',
      detailed: 'Предложите близкому человеку знакомое удовольствие: приготовить любимое блюдо или пройтись по старому маршруту. Оставьте в планах время для разговора без заранее выбранной темы.',
    },
    en: {
      short: 'A small gesture can bring warmth to a meeting. Think of something you both enjoy.',
      detailed: 'Invite someone close to share a familiar pleasure, like making a favourite dish or revisiting an old walking route. Leave room for a conversation without an agenda.',
    },
  },
};

export function interpretation({ planet, aspect, natal }: Interval, language: Language): Interpretation | undefined {
  const key = aspect as Aspect;
  const translation = individual[`${planet}:${key}:${natal.id}`] ?? general[key];
  return translation?.[language];
}
