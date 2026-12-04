import { describe, it, expect, vi } from 'vitest';
import { EventBus } from '../../core/events/EventBus';
import { EVENTS } from '../../core/events/eventTypes';
import { MapConfigService } from '../../services/MapConfigService';
import { buildStationPopupNode } from '../Map/popupBuilder';

describe('buildStationPopupNode', () => {
  it('renders station popup fields and emits edit/delete events on button click', () => {
    const eventBus = new EventBus();
    const mapConfig = new MapConfigService();
    const editSpy = vi.fn();
    const deleteSpy = vi.fn();

    eventBus.subscribe(EVENTS.STATION_EDIT_REQUESTED, editSpy);
    eventBus.subscribe(EVENTS.STATION_DELETE_REQUESTED, deleteSpy);

    const station = {
      id: 3,
      name: 'АГНКС «Газпром Метан-1»',
      fuel_type: 'Метан (КПГ)',
      latitude: 48.51624,
      longitude: 135.09384,
      address: 'г. Хабаровск, ул. Воронежская, 129',
      working_hours: 'Круглосуточно',
      phone: '+7 (4212) 70-14-00',
      price: 24.8,
    };

    const node = buildStationPopupNode(station, { eventBus, mapConfig });
    expect(node.textContent).toContain('АГНКС «Газпром Метан-1»');
    expect(node.textContent).toContain('24.80 ₽');
    expect(node.textContent).toContain('г. Хабаровск, ул. Воронежская, 129');

    node.querySelector('.btn--secondary').click();
    node.querySelector('.btn--danger').click();

    expect(editSpy).toHaveBeenCalledWith(station);
    expect(deleteSpy).toHaveBeenCalledWith(station);
  });
});
