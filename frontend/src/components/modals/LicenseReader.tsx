import { useState } from 'react';
import { useLanguage } from '../../hooks/useLanguage';
import { Icon } from '../ui/Icon';

// Only the inline formats used by the bundled notices. Never inject HTML.
function inline(text: string) {
  return text.split(/(\[[^\]]+\]\([^)]+\)|`[^`]+`|\*\*[^*]+\*\*|\*[^*]+\*)/g).map((part, i) => {
    const link = part.match(/^\[([^\]]+)\]\(([^)]+)\)$/);
    if (link) {
      const [, label, url] = link;
      return url.startsWith('https://')
        ? <a key={i} href={url} target="_blank" rel="noopener noreferrer">{label}</a>
        : label;
    }
    if (part.startsWith('**')) return <strong key={i}>{part.slice(2, -2)}</strong>;
    if (part.startsWith('*')) return <em key={i}>{part.slice(1, -1)}</em>;
    if (part.startsWith('`')) return <code key={i}>{part.slice(1, -1)}</code>;
    return part;
  });
}

function NoticeTable({ text }: { text: string }) {
  const rows = text.split('\n').slice(2).map(row => row.split('|').slice(1, -1).map(cell => cell.trim()));
  return (
    <div className="licenses__rows">
      {rows.map(([name, value, source, terms]) => source ? (
        <section key={name} className="licenses__source">
          <h4>{inline(name)}</h4>
          <p>{inline(source)}</p>
          <p>{inline(terms)}</p>
          <small>{inline(value)}</small>
        </section>
      ) : (
        <div key={name} className="licenses__component">
          <span>{inline(name)}</span>
          <strong>{value}</strong>
        </div>
      ))}
    </div>
  );
}

function NoticeBody({ text }: { text: string }) {
  return text.trim().split(/\n\s*\n/).map((block, i) => {
    if (block.startsWith('|')) return <NoticeTable key={i} text={block} />;
    if (/^\s*[-*] /.test(block)) {
      const items = block.trim().split(/^\s*[-*] /m).slice(1);
      return <ul key={i}>{items.map(item => <li key={item}>{inline(item)}</li>)}</ul>;
    }
    return <p key={i}>{inline(block)}</p>;
  });
}

export default function LicenseReader({ text, onBack }: { text: string; onBack: () => void }) {
  const { t } = useLanguage();
  const [page, setPage] = useState(0);
  const pages = ['Kosmika', t('licenseComponents'), t('licenseSources')];
  const sections = text.replace(/\r\n/g, '\n').split(/^(?=#{1,3} )/m);
  const headings: Record<string, string> = {
    'Copyright notices': t('licenseCredits'),
    'Bundled data': t('licenseData'),
    'Algorithms and references': t('licenseReferences'),
  };

  return (
    <div className="licenses">
      <button className="licenses__back" type="button" onClick={onBack}>
        <Icon name="chevron" size={14} /> {t('aboutProject')}
      </button>
      <div className="licenses__pages" role="group" aria-label={t('licenses')}>
        {pages.map((label, index) => (
          <button type="button" key={label} aria-pressed={page === index} onClick={() => setPage(index)}>
            {label}
          </button>
        ))}
      </div>
      <article key={page} tabIndex={0} aria-label={pages[page]} className="licenses__content">
        {sections.map((section, index) => {
          const [first, ...body] = section.trim().split('\n');
          const title = first.replace(/^#+ /, '');
          const isSource = title === 'Bundled data' || title === 'Algorithms and references';
          const sectionPage = index === 0 ? 0 : isSource ? 2 : 1;
          if (sectionPage !== page) return null;
          const showTitle = title !== 'Third-party notices' && title !== 'Software dependencies';
          return (
            <section key={title}>
              {showTitle && <h3>{headings[title] ?? title}</h3>}
              <div lang="en"><NoticeBody text={body.join('\n')} /></div>
            </section>
          );
        })}
      </article>
    </div>
  );
}
