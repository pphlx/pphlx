(function () {
  'use strict';

  const THEME_KEY = 'beacon-theme';

  // 1. Theme toggle (dark / light)
  const savedTheme = localStorage.getItem(THEME_KEY);
  if (savedTheme === 'light' || savedTheme === 'dark') {
    document.documentElement.setAttribute('data-theme', savedTheme);
  }
  const themeBtn = document.getElementById('beacon-theme-btn');
  if (themeBtn) {
    const syncIcon = () => {
      const isLight = document.documentElement.getAttribute('data-theme') === 'light';
      themeBtn.textContent = isLight ? '☾ Dark' : '☀ Light';
      themeBtn.title = isLight ? 'Switch to dark mode' : 'Switch to light mode';
    };
    syncIcon();
    themeBtn.addEventListener('click', () => {
      const cur = document.documentElement.getAttribute('data-theme') === 'light' ? 'dark' : 'light';
      document.documentElement.setAttribute('data-theme', cur);
      localStorage.setItem(THEME_KEY, cur);
      syncIcon();
    });
  }

  // 2. Mobile sidebar toggle
  const menuBtn = document.getElementById('beacon-menu-btn');
  const sidebar = document.getElementById('beacon-sidebar');
  if (menuBtn && sidebar) {
    menuBtn.addEventListener('click', () => sidebar.classList.toggle('open'));
  }

  // 3. Interactive <Tabs> components
  document.querySelectorAll('.beacon-tabs').forEach((tabsEl) => {
    const panels = Array.from(tabsEl.querySelectorAll('.beacon-tab-item'));
    if (panels.length === 0) return;
    const bar = document.createElement('div');
    bar.className = 'beacon-tab-list';
    bar.setAttribute('role', 'tablist');

    panels.forEach((panel, idx) => {
      const btn = document.createElement('button');
      btn.type = 'button';
      btn.className = 'beacon-tab-btn' + (idx === 0 ? ' active' : '');
      btn.setAttribute('role', 'tab');
      btn.textContent = panel.getAttribute('data-label') || `Tab ${idx + 1}`;
      btn.addEventListener('click', () => {
        bar.querySelectorAll('.beacon-tab-btn').forEach((b) => b.classList.remove('active'));
        panels.forEach((p) => p.classList.remove('active'));
        btn.classList.add('active');
        panel.classList.add('active');
      });
      bar.appendChild(btn);
      if (idx === 0) panel.classList.add('active');
    });
    tabsEl.insertBefore(bar, tabsEl.firstChild);
  });

  // 4. Copy buttons & heading anchor links
  document.querySelectorAll('.beacon-article pre').forEach((pre) => {
    const btn = document.createElement('button');
    btn.type = 'button';
    btn.className = 'beacon-copy-btn';
    btn.textContent = 'Copy';
    btn.addEventListener('click', async () => {
      const code = pre.querySelector('code');
      const text = code ? code.textContent : pre.textContent;
      try {
        await navigator.clipboard.writeText(text || '');
        btn.textContent = 'Copied!';
        setTimeout(() => { btn.textContent = 'Copy'; }, 1400);
      } catch (_) {
        btn.textContent = 'Failed';
        setTimeout(() => { btn.textContent = 'Copy'; }, 1400);
      }
    });
    pre.appendChild(btn);
  });

  document.querySelectorAll('.beacon-article h2[id], .beacon-article h3[id]').forEach((h) => {
    const a = document.createElement('a');
    a.className = 'beacon-anchor';
    a.href = '#' + h.id;
    a.textContent = '#';
    a.setAttribute('aria-label', 'Link to section');
    h.appendChild(a);
  });

  // 5. Load content-manifest.json to drive Sidebar, TOC, Prev/Next, and Search
  function normalizePath(p) {
    if (!p) return '/';
    let clean = p.split('?')[0].split('#')[0];
    clean = clean.replace(/\/index\.(html|php)$/i, '/');
    clean = clean.replace(/\.(html|php)$/i, '');
    if (!clean.startsWith('/')) clean = '/' + clean;
    if (clean.length > 1 && clean.endsWith('/')) clean = clean.slice(0, -1);
    return clean || '/';
  }

  function pageHref(entry) {
    return entry.url || (entry.slug ? '/' + entry.slug : '/');
  }

  function groupLabel(entry) {
    if (entry.frontmatter && entry.frontmatter.group) return String(entry.frontmatter.group);
    if (!entry.slug || !entry.slug.includes('/')) return 'Overview';
    const seg = entry.slug.split('/')[0];
    return seg.charAt(0).toUpperCase() + seg.slice(1);
  }

  function sortOrder(entry) {
    if (entry.frontmatter && typeof entry.frontmatter.order === 'number') {
      return entry.frontmatter.order;
    }
    return 999;
  }

  let manifestCache = [];
  const currentNorm = normalizePath(window.location.pathname);

  function renderNavigation(items) {
    const publicItems = items.filter((it) => !(it.frontmatter && it.frontmatter.draft === true));
    publicItems.sort((a, b) => {
      const ga = groupLabel(a);
      const gb = groupLabel(b);
      if (ga === gb) {
        const oa = sortOrder(a);
        const ob = sortOrder(b);
        if (oa !== ob) return oa - ob;
        return (a.title || a.slug).localeCompare(b.title || b.slug);
      }
      const rank = { Overview: 0, Guides: 1, Reference: 2 };
      const ra = rank[ga] !== undefined ? rank[ga] : 10;
      const rb = rank[gb] !== undefined ? rank[gb] : 10;
      if (ra !== rb) return ra - rb;
      return ga.localeCompare(gb);
    });

    // Collapsible Left Sidebar Groups (Starlight-style)
    if (sidebar) {
      const groups = new Map();
      publicItems.forEach((entry) => {
        const g = groupLabel(entry);
        if (!groups.has(g)) groups.set(g, []);
        groups.get(g).push(entry);
      });
      sidebar.innerHTML = '';
      groups.forEach((entries, label) => {
        const details = document.createElement('details');
        details.className = 'beacon-nav-group';
        details.open = true;

        const summary = document.createElement('summary');
        summary.className = 'beacon-nav-heading';
        summary.innerHTML = `<span></span><svg class="beacon-caret" viewBox="0 0 16 16" width="14" height="14" fill="currentColor" aria-hidden="true"><path d="M4.22 6.22a.75.75 0 0 1 1.06 0L8 8.94l2.72-2.72a.75.75 0 1 1 1.06 1.06l-3.25 3.25a.75.75 0 0 1-1.06 0L4.22 7.28a.75.75 0 0 1 0-1.06Z"/></svg>`;
        summary.querySelector('span').textContent = label;
        details.appendChild(summary);

        const ul = document.createElement('ul');
        ul.className = 'beacon-nav-list';
        entries.forEach((entry) => {
          const li = document.createElement('li');
          const a = document.createElement('a');
          a.className = 'beacon-nav-link';
          if (normalizePath(pageHref(entry)) === currentNorm) {
            a.classList.add('active');
          }
          a.href = pageHref(entry);
          a.textContent = entry.title || entry.slug || 'Home';
          li.appendChild(a);
          ul.appendChild(li);
        });
        details.appendChild(ul);
        sidebar.appendChild(details);
      });
    }

    // Current page TOC & Prev/Next
    const curIdx = publicItems.findIndex((it) => normalizePath(pageHref(it)) === currentNorm);
    const tocList = document.getElementById('beacon-toc-list');
    if (tocList) {
      const headings = curIdx >= 0 && Array.isArray(publicItems[curIdx].headings)
        ? publicItems[curIdx].headings.filter((h) => h.depth >= 2 && h.depth <= 3)
        : [];
      tocList.innerHTML = '';
      // Add "Overview" link pointing to top of page (Starlight-style)
      const ovLi = document.createElement('li');
      const ovA = document.createElement('a');
      ovA.className = 'beacon-toc-link active';
      ovA.href = '#_top';
      ovA.textContent = 'Overview';
      ovLi.appendChild(ovA);
      tocList.appendChild(ovLi);

      headings.forEach((h) => {
        const li = document.createElement('li');
        const a = document.createElement('a');
        a.className = 'beacon-toc-link depth-' + h.depth;
        a.href = '#' + h.slug;
        a.textContent = h.text;
        li.appendChild(a);
        tocList.appendChild(li);
      });
      setupTocScrollSpy();
    }

    const pager = document.getElementById('beacon-pagination');
    if (pager && curIdx >= 0) {
      pager.innerHTML = '';
      const prev = publicItems[curIdx - 1];
      const next = publicItems[curIdx + 1];
      if (prev) {
        const a = document.createElement('a');
        a.className = 'beacon-page-link prev';
        a.href = pageHref(prev);
        a.innerHTML = `<span class="beacon-page-arrow" aria-hidden="true">←</span><span><span class="beacon-page-label">Previous</span><span class="beacon-page-title"></span></span>`;
        a.querySelector('.beacon-page-title').textContent = prev.title || prev.slug || 'Home';
        pager.appendChild(a);
      }
      if (next) {
        const a = document.createElement('a');
        a.className = 'beacon-page-link next';
        a.href = pageHref(next);
        a.innerHTML = `<span><span class="beacon-page-label">Next</span><span class="beacon-page-title"></span></span><span class="beacon-page-arrow" aria-hidden="true">→</span>`;
        a.querySelector('.beacon-page-title').textContent = next.title || next.slug || 'Home';
        pager.appendChild(a);
      }
    }
  }

  function setupTocScrollSpy() {
    const links = Array.from(document.querySelectorAll('.beacon-toc-link'));
    if (links.length === 0) return;
    const targets = links
      .map((l) => {
        const id = l.getAttribute('href').slice(1);
        return { link: l, id, el: id === '_top' ? null : document.getElementById(id) };
      })
      .filter((t) => t.id === '_top' || t.el);

    const onScroll = () => {
      let active = targets[0];
      for (const t of targets) {
        if (t.el && t.el.getBoundingClientRect().top <= 110) {
          active = t;
        }
      }
      links.forEach((l) => l.classList.remove('active'));
      if (active) active.link.classList.add('active');
    };
    window.addEventListener('scroll', onScroll, { passive: true });
    onScroll();
  }

  fetch('/content-manifest.json')
    .then((r) => (r.ok ? r.json() : []))
    .then((data) => {
      manifestCache = Array.isArray(data) ? data : [];
      renderNavigation(manifestCache);
    })
    .catch(() => {});

  // 6. Zero-Server Instant Search Modal (Ctrl+K or /)
  const backdrop = document.getElementById('beacon-search-backdrop');
  const openBtn = document.getElementById('beacon-search-btn');
  const input = document.getElementById('beacon-search-input');
  const resultsEl = document.getElementById('beacon-search-results');

  function openSearch() {
    if (!backdrop || !input) return;
    backdrop.classList.add('open');
    input.value = '';
    renderSearch('');
    setTimeout(() => input.focus(), 10);
  }

  function closeSearch() {
    if (backdrop) backdrop.classList.remove('open');
  }

  function renderSearch(query) {
    if (!resultsEl) return;
    const q = query.trim().toLowerCase();
    const matches = manifestCache
      .filter((it) => !(it.frontmatter && it.frontmatter.draft === true))
      .filter((it) => {
        if (!q) return true;
        const hay = [
          it.title || '',
          it.description || '',
          it.excerpt || '',
          ...(it.headings || []).map((h) => h.text)
        ].join(' ').toLowerCase();
        return hay.includes(q);
      });

    resultsEl.innerHTML = '';
    if (matches.length === 0) {
      resultsEl.innerHTML = '<div class="beacon-search-empty">No matching docs found.</div>';
      return;
    }

    matches.forEach((item, idx) => {
      const a = document.createElement('a');
      a.className = 'beacon-search-item' + (idx === 0 ? ' active' : '');
      a.href = pageHref(item);
      const t = document.createElement('div');
      t.className = 'beacon-search-item-title';
      t.textContent = item.title || item.slug || 'Home';
      const d = document.createElement('div');
      d.className = 'beacon-search-item-desc';
      d.textContent = item.description || item.excerpt || '';
      a.appendChild(t);
      a.appendChild(d);
      resultsEl.appendChild(a);
    });
  }

  if (openBtn) openBtn.addEventListener('click', openSearch);
  if (backdrop) {
    backdrop.addEventListener('click', (e) => {
      if (e.target === backdrop) closeSearch();
    });
  }
  if (input) {
    input.addEventListener('input', () => renderSearch(input.value));
    input.addEventListener('keydown', (e) => {
      const items = Array.from(resultsEl.querySelectorAll('.beacon-search-item'));
      let activeIdx = items.findIndex((el) => el.classList.contains('active'));
      if (e.key === 'Escape') {
        closeSearch();
      } else if (e.key === 'ArrowDown' && items.length > 0) {
        e.preventDefault();
        activeIdx = (activeIdx + 1) % items.length;
        items.forEach((el, i) => el.classList.toggle('active', i === activeIdx));
      } else if (e.key === 'ArrowUp' && items.length > 0) {
        e.preventDefault();
        activeIdx = (activeIdx - 1 + items.length) % items.length;
        items.forEach((el, i) => el.classList.toggle('active', i === activeIdx));
      } else if (e.key === 'Enter' && activeIdx >= 0) {
        e.preventDefault();
        window.location.href = items[activeIdx].href;
      }
    });
  }

  document.addEventListener('keydown', (e) => {
    const isInput = ['INPUT', 'TEXTAREA'].includes(document.activeElement?.tagName || '');
    if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
      e.preventDefault();
      openSearch();
    } else if (!isInput && e.key === '/') {
      e.preventDefault();
      openSearch();
    } else if (e.key === 'Escape') {
      closeSearch();
    }
  });
})();
