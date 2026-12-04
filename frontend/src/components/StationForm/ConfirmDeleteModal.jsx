import React, { useState } from 'react';

export function ConfirmDeleteModal({ station, onConfirm, onCancel }) {
  const [busy, setBusy] = useState(false);

  if (!station) return null;

  const handleConfirm = async () => {
    setBusy(true);
    try {
      await onConfirm(station);
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="modal-backdrop" role="dialog" aria-modal="true" aria-labelledby="delete-title">
      <div className="confirm-modal">
        <h3 id="delete-title" className="confirm-modal__title">Удалить газозаправочную станцию?</h3>
        <p className="confirm-modal__text">
          Запись <strong>{station.name}</strong> ({station.address}) будет удалена из базы данных MySQL и убрана с карты.
        </p>
        <div className="confirm-modal__actions">
          <button type="button" className="btn btn--ghost" onClick={onCancel} disabled={busy}>
            Отмена
          </button>
          <button type="button" className="btn btn--danger" onClick={handleConfirm} disabled={busy}>
            {busy ? 'Удаление...' : 'Подтвердить удаление'}
          </button>
        </div>
      </div>
    </div>
  );
}
