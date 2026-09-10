// Панель просмотра состояний: открывает модалки и состояния форм напрямую,
// без прохождения логики. Только для просмотра вёрстки.
(function () {
  const states = [
    ['Модалка: удалить группу', () => {
      showGroups('groups-delete').then(() => {
        document.getElementById('deleteGroupSelect').value = 1;
        openDeleteGroupConfirm();
      });
    }],
    ['Модалка: удалить группу — ошибка', () => {
      showGroups('groups-delete').then(() => {
        document.getElementById('deleteGroupSelect').value = 1;
        openDeleteGroupConfirm();
        const e = document.getElementById('deleteGroupError');
        e.textContent = 'Введите слово «удалить» для подтверждения.';
        e.style.display = 'block';
      });
    }],
    ['Модалка: удалить компанию', () => {
      showCompanies('companies-delete').then(() => {
        document.getElementById('deleteCompanySelect').value = 1;
        openDeleteCompanyConfirm();
      });
    }],
    ['Модалка: удалить банк', () => {
      showBanks('banks-delete').then(() => {
        document.getElementById('deleteBankSelect').value = 1;
        openDeleteBankConfirm();
      });
    }],
    ['Счёт добавлен — сообщение', () => {
      showAccounts('accounts-add').then(() => setMsg('accountAddError', 'Счёт добавлен.', false));
    }],
    ['Счёт — ошибка добавления', () => {
      showAccounts('accounts-add').then(() => setMsg('accountAddError', 'Счёт с таким номером уже существует.', true));
    }],
    ['Удаление счёта — ошибка', () => {
      showAccounts('accounts-delete').then(() => setMsg('accountDeleteError', 'Ошибка удаления.', true));
    }],
    ['Удаление банка — ошибка', () => {
      showBanks('banks-delete').then(() => setMsg('bankDeleteError', 'К банку привязаны счета — удаление запрещено.', true));
    }],
    ['Удаление группы — не выбрана', () => {
      showGroups('groups-delete').then(() => setMsg('groupDeleteError', 'Сначала выберите группу.', true));
    }],
    ['Импорт: остановка (диалог 1)', () => {
      showAccounts('accounts-import').then(() => showImportInfoDialog('Файл не содержит обязательный столбец «Номер счёта». Импорт остановлен на строке 1.'));
    }],
    ['Импорт: новый владелец — ООО', () => {
      showAccounts('accounts-import').then(() => showImportOwnerDialog({ owner_company: 'ООО «Дельта Трейд»' }));
    }],
    ['Импорт: новый владелец — ИП', () => {
      showAccounts('accounts-import').then(() => showImportOwnerDialog({ owner_full_name: 'Сидоров Сидор Сидорович' }));
    }],
    ['Импорт: новый владелец — ошибка', () => {
      showAccounts('accounts-import').then(() => showImportOwnerDialog({ owner_company: 'ООО «Дельта Трейд»' }).then(() => {
        const e = document.getElementById('importOwnerError');
        e.textContent = 'Выберите группу или создайте новую.';
        e.style.display = 'block';
      }));
    }],
    ['Импорт: новый банк', () => {
      showAccounts('accounts-import').then(() => showImportBankDialog({ bank_name: 'Тинькофф Банк' }));
    }],
    ['Импорт: отчёты в журнале', () => {
      showAccounts('accounts-import').then(() => {
        document.getElementById('importReportsLog').innerHTML = '';
        logImportReport({ filename: 'accounts_march.xlsx', created_accounts: 12, skipped_existing: 3 });
        logImportReport({ filename: 'accounts_april.xlsx', cancelled_at_row: 14 });
        logImportReport({ filename: 'broken.csv', error: 'Неверный формат файла.' });
        document.getElementById('accountImportStatus').textContent = 'Импорт завершён.';
      });
    }],
    ['Dropzone: перетаскивание', () => {
      showAccounts('accounts-import').then(() => document.getElementById('accountDropZone').classList.add('dragover'));
    }],
    ['Форма: ошибка добавления компании', () => {
      showCompanies('companies-add').then(() => {
        const e = document.getElementById('companyFormError');
        e.textContent = 'Заполните либо Фамилию и Имя, либо Наименование компании. Одновременно оба варианта заполнять нельзя.';
        e.style.display = 'block';
      });
    }],
    ['Форма: изменения сохранены', () => {
      showCompanies('companies-edit').then(() => {
        document.getElementById('editCompanySelect').value = 1;
        loadCompanyForEdit();
        const e = document.getElementById('editCompanyError');
        e.textContent = 'Изменения сохранены.';
        e.style.display = 'block';
      });
    }],
    ['Счета: пустой результат', () => {
      showAccounts('accounts-view').then(() => renderAccountsList({ items: [], total: 0, page: 1, page_size: 20 }));
    }],
    ['Счета: пагинация, стр. 2', () => {
      showAccounts('accounts-view').then(() => { accountsPage = 2; loadAccountsView(); });
    }],
    ['Закрыть все окна', () => {
      document.querySelectorAll('.modal-overlay').forEach(m => (m.style.display = 'none'));
      document.querySelectorAll('.dragover').forEach(z => z.classList.remove('dragover'));
    }],
  ];

  const bar = document.createElement('div');
  bar.style.cssText = 'position:fixed;right:16px;bottom:16px;z-index:9999;font:13px/1.3 Arial,sans-serif';
  const toggle = document.createElement('button');
  toggle.textContent = 'Состояния';
  toggle.style.cssText = 'border:0;border-radius:999px;background:#171717;color:#fff;padding:11px 18px;font-weight:700;cursor:pointer;box-shadow:0 6px 20px rgba(0,0,0,.25)';
  const list = document.createElement('div');
  list.style.cssText = 'display:none;flex-direction:column;gap:4px;margin-bottom:10px;max-height:70vh;overflow:auto;background:#fff;border:1px solid #e5e7eb;border-radius:12px;padding:10px;box-shadow:0 12px 40px rgba(0,0,0,.18);width:280px';
  states.forEach(([label, run]) => {
    const b = document.createElement('button');
    b.textContent = label;
    b.style.cssText = 'text-align:left;border:1px solid #e5e7eb;background:#fafafa;border-radius:8px;padding:9px 11px;cursor:pointer;font:13px/1.3 Arial,sans-serif';
    b.onmouseenter = () => (b.style.background = '#f1f2f4');
    b.onmouseleave = () => (b.style.background = '#fafafa');
    b.onclick = run;
    list.appendChild(b);
  });
  toggle.onclick = () => {
    const open = list.style.display === 'flex';
    list.style.display = open ? 'none' : 'flex';
    toggle.textContent = open ? 'Состояния' : 'Скрыть';
  };
  bar.appendChild(list);
  bar.appendChild(toggle);
  document.addEventListener('DOMContentLoaded', () => document.body.appendChild(bar));
})();
