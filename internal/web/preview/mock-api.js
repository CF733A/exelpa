// Заглушка бэкенда: перехватывает fetch('/api/...') и отвечает из памяти.
// Нужна только для просмотра вёрстки — в реальном приложении не используется.
(function () {
  const groups = [
    { id: 1, name: 'Группа Альфа' },
    { id: 2, name: 'Группа Бета' },
    { id: 3, name: 'Группа Гамма' },
  ];
  const companies = [
    { id: 1, group_id: 1, group_name: 'Группа Альфа', is_individual: false, company_name: 'ООО «Компания Альфа»', last_name: '', first_name: '', middle_name: '' },
    { id: 2, group_id: 1, group_name: 'Группа Альфа', is_individual: true, company_name: '', last_name: 'Иванов', first_name: 'Иван', middle_name: 'Иванович' },
    { id: 3, group_id: 2, group_name: 'Группа Бета', is_individual: false, company_name: 'ООО «Бета»', last_name: '', first_name: '', middle_name: '' },
    { id: 4, group_id: 3, group_name: 'Группа Гамма', is_individual: true, company_name: '', last_name: 'Петров', first_name: 'Пётр', middle_name: 'Петрович' },
  ];
  const banks = [
    { id: 1, name: 'Сбербанк', bik: '044525225' },
    { id: 2, name: 'ВТБ', bik: '044525187' },
    { id: 3, name: 'Альфа-Банк', bik: '044525593' },
  ];
  const accounts = [
    { id: 1, owner_id: 1, bank_id: 1, number: '40702810000000000001', is_transit: false },
    { id: 2, owner_id: 1, bank_id: 2, number: '40702810000000000003', is_transit: true },
    { id: 3, owner_id: 2, bank_id: 3, number: '40802810000000000011', is_transit: false },
    { id: 4, owner_id: 3, bank_id: 1, number: '40702810000000000002', is_transit: false },
    { id: 5, owner_id: 4, bank_id: 2, number: '40802810000000000022', is_transit: false },
  ];
  // достаточно записей, чтобы увидеть пагинацию (page_size = 20)
  for (let i = 6; i <= 28; i++) {
    accounts.push({ id: i, owner_id: 1 + (i % 4), bank_id: 1 + (i % 3), number: '4070281000000000' + String(1000 + i), is_transit: i % 7 === 0 });
  }
  let nextId = 100;

  const display = c => (c.is_individual ? 'ИП ' + [c.last_name, c.first_name, c.middle_name].filter(Boolean).join(' ') : c.company_name);
  const json = (body, status = 200) => new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });

  // сценарий импорта: последовательность ответов сервера при загрузке файла
  let importStep = 0;
  const importFlow = [
    { dialog: '2', session_id: 's1', owner_company: 'ООО «Дельта Трейд»' },
    { dialog: '3', session_id: 's1', bank_name: 'Тинькофф Банк' },
    { filename: 'accounts.xlsx', created_accounts: 12, skipped_existing: 3 },
  ];

  const origFetch = window.fetch.bind(window);
  window.fetch = function (input, init) {
    const url = typeof input === 'string' ? input : input.url;
    const method = ((init && init.method) || 'GET').toUpperCase();
    if (!url.startsWith('/api/')) return origFetch(input, init);
    const body = init && init.body && typeof init.body === 'string' ? JSON.parse(init.body) : null;
    const [path, query] = url.split('?');
    const q = new URLSearchParams(query || '');
    const idOf = prefix => parseInt(path.slice(prefix.length), 10);

    // --- группы ---
    if (path === '/api/groups' && method === 'GET') return Promise.resolve(json(groups));
    if (path === '/api/groups' && method === 'POST') {
      if (!body.name) return Promise.resolve(json({ error: 'Введите название группы.' }, 400));
      if (groups.some(g => g.name === body.name)) return Promise.resolve(json({ error: 'Группа с таким названием уже существует.' }, 409));
      groups.push({ id: nextId++, name: body.name });
      return Promise.resolve(json({ ok: true }));
    }
    if (path.startsWith('/api/groups/') && method === 'PUT') {
      const g = groups.find(x => x.id === idOf('/api/groups/'));
      if (!body.name) return Promise.resolve(json({ error: 'Введите новое название.' }, 400));
      if (g) g.name = body.name;
      return Promise.resolve(json({ ok: true }));
    }
    if (path.startsWith('/api/groups/') && method === 'DELETE') {
      const id = idOf('/api/groups/');
      if (companies.some(c => c.group_id === id)) return Promise.resolve(json({ error: 'В группе есть компании — удаление запрещено.' }, 409));
      const i = groups.findIndex(x => x.id === id);
      if (i > -1) groups.splice(i, 1);
      return Promise.resolve(json({ ok: true }));
    }

    // --- компании ---
    if (path === '/api/companies' && method === 'GET') {
      const gid = q.get('group_id');
      return Promise.resolve(json(gid ? companies.filter(c => String(c.group_id) === gid) : companies));
    }
    if (path === '/api/companies' && method === 'POST') {
      const person = !!(body.last_name || body.first_name);
      if (person && body.company_name) return Promise.resolve(json({ error: 'Заполните либо Фамилию и Имя, либо Наименование компании. Одновременно оба варианта заполнять нельзя.' }, 400));
      if (!person && !body.company_name) return Promise.resolve(json({ error: 'Заполните либо Фамилию и Имя, либо Наименование компании.' }, 400));
      if (person && (!body.last_name || !body.first_name)) return Promise.resolve(json({ error: 'Для физического лица обязательны Фамилия и Имя.' }, 400));
      if (!body.group_id) return Promise.resolve(json({ error: 'Выберите группу.' }, 400));
      const g = groups.find(x => x.id === body.group_id);
      companies.push({ id: nextId++, group_id: body.group_id, group_name: g ? g.name : '', is_individual: person, company_name: body.company_name, last_name: body.last_name, first_name: body.first_name, middle_name: body.middle_name });
      return Promise.resolve(json({ ok: true }));
    }
    if (path.startsWith('/api/companies/') && method === 'PUT') {
      const c = companies.find(x => x.id === idOf('/api/companies/'));
      const person = !!(body.last_name || body.first_name);
      if (person && body.company_name) return Promise.resolve(json({ error: 'Заполните либо Фамилию и Имя, либо Наименование компании. Одновременно оба варианта заполнять нельзя.' }, 400));
      if (!person && !body.company_name) return Promise.resolve(json({ error: 'Заполните либо Фамилию и Имя, либо Наименование компании.' }, 400));
      if (c) {
        const g = groups.find(x => x.id === body.group_id);
        Object.assign(c, body, { is_individual: person, group_name: g ? g.name : c.group_name });
      }
      return Promise.resolve(json({ ok: true }));
    }
    if (path.startsWith('/api/companies/') && method === 'DELETE') {
      const id = idOf('/api/companies/');
      if (accounts.some(a => a.owner_id === id)) return Promise.resolve(json({ error: 'У компании есть счета — удаление запрещено.' }, 409));
      const i = companies.findIndex(x => x.id === id);
      if (i > -1) companies.splice(i, 1);
      return Promise.resolve(json({ ok: true }));
    }

    // --- банки ---
    if (path === '/api/banks' && method === 'GET') return Promise.resolve(json(banks));
    if (path === '/api/banks' && method === 'POST') {
      if (!body.name) return Promise.resolve(json({ error: 'Введите название банка.' }, 400));
      banks.push({ id: nextId++, name: body.name, bik: body.bik });
      return Promise.resolve(json({ ok: true }));
    }
    if (path.startsWith('/api/banks/') && method === 'PUT') {
      const b = banks.find(x => x.id === idOf('/api/banks/'));
      if (!body.name) return Promise.resolve(json({ error: 'Введите название банка.' }, 400));
      if (b) Object.assign(b, body);
      return Promise.resolve(json({ ok: true }));
    }
    if (path.startsWith('/api/banks/') && method === 'DELETE') {
      const id = idOf('/api/banks/');
      if (accounts.some(a => a.bank_id === id)) return Promise.resolve(json({ error: 'К банку привязаны счета — удаление запрещено.' }, 409));
      const i = banks.findIndex(x => x.id === id);
      if (i > -1) banks.splice(i, 1);
      return Promise.resolve(json({ ok: true }));
    }

    // --- счета ---
    if (path === '/api/accounts' && method === 'GET') {
      const owner = q.get('owner_id'), bank = q.get('bank_id');
      const page = parseInt(q.get('page') || '1', 10);
      const size = parseInt(q.get('page_size') || '20', 10);
      let items = accounts.filter(a => (!owner || String(a.owner_id) === owner) && (!bank || String(a.bank_id) === bank));
      const total = items.length;
      items = items.slice((page - 1) * size, page * size).map(a => {
        const c = companies.find(x => x.id === a.owner_id), b = banks.find(x => x.id === a.bank_id);
        return Object.assign({}, a, { owner_display_name: c ? display(c) : '—', bank_name: b ? b.name : '—' });
      });
      return Promise.resolve(json({ items, total, page, page_size: size }));
    }
    if (path === '/api/accounts' && method === 'POST') {
      if (!body.owner_id) return Promise.resolve(json({ error: 'Выберите владельца.' }, 400));
      if (!body.bank_id) return Promise.resolve(json({ error: 'Выберите банк.' }, 400));
      if (!/^\d+$/.test(body.number || '')) return Promise.resolve(json({ error: 'Номер счёта должен содержать только цифры.' }, 400));
      if (accounts.some(a => a.number === body.number)) return Promise.resolve(json({ error: 'Счёт с таким номером уже существует.' }, 409));
      accounts.push({ id: nextId++, owner_id: body.owner_id, bank_id: body.bank_id, number: body.number, is_transit: !!body.is_transit });
      return Promise.resolve(json({ ok: true }));
    }
    if (path.startsWith('/api/accounts/import')) {
      if (path.endsWith('/resolve')) {
        if (body && body.cancel) {
          importStep = 0;
          return Promise.resolve(json({ filename: 'accounts.xlsx', cancelled_at_row: 14 }));
        }
        const next = importFlow[Math.min(importStep++, importFlow.length - 1)];
        if (importStep >= importFlow.length) importStep = 0;
        return Promise.resolve(json(next));
      }
      importStep = 0;
      return Promise.resolve(json(importFlow[importStep++]));
    }
    if (path.startsWith('/api/accounts/') && method === 'PUT') {
      const a = accounts.find(x => x.id === idOf('/api/accounts/'));
      if (!/^\d+$/.test(body.number || '')) return Promise.resolve(json({ error: 'Номер счёта должен содержать только цифры.' }, 400));
      if (a) Object.assign(a, body);
      return Promise.resolve(json({ ok: true }));
    }
    if (path.startsWith('/api/accounts/') && method === 'DELETE') {
      const i = accounts.findIndex(x => x.id === idOf('/api/accounts/'));
      if (i > -1) accounts.splice(i, 1);
      return Promise.resolve(json({ ok: true }));
    }

    return Promise.resolve(json({ error: 'Заглушка: маршрут не описан — ' + method + ' ' + path }, 404));
  };
})();
