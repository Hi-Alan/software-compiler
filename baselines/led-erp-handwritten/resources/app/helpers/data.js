/**
 * Track A data formatting helpers (M1: money + datetime + state maps).
 * Money is stored in cents on the backend (D11: integer, 单位分).
 */

export function formatMoney(cents, { symbol = '¥', decimals = 2 } = {}) {
    const value = Number(cents ?? 0) / 100;
    return symbol + value.toFixed(decimals);
}

export function formatDateTime(value) {
    if (!value) {
        return '';
    }
    // '2026-09-04T08:00:00.000000Z' → '2026-09-04 08:00'
    const normalized = String(value).replace('T', ' ').slice(0, 16);
    return normalized;
}

/**
 * State → badge style / text maps. Keys mirror backend lifecycle vocabularies
 * (quotation: draft/pending_approval/approved/cancelled; sales-order: the
 * same minus pending_approval).
 */
export const STATE_BADGE = {
    draft: { text: '草稿', cls: 'bg-gray-100 text-gray-700' },
    pending_approval: { text: '待审核', cls: 'bg-yellow-100 text-yellow-800' },
    approved: { text: '已审核', cls: 'bg-green-100 text-green-800' },
    cancelled: { text: '已取消', cls: 'bg-red-100 text-red-700' },
    active: { text: '启用', cls: 'bg-green-100 text-green-800' },
    discontinued: { text: '停用', cls: 'bg-gray-100 text-gray-600' },
};

export function stateBadge(state) {
    return STATE_BADGE[state] || { text: state ?? '', cls: 'bg-gray-100 text-gray-700' };
}

export const PARTNER_LEVEL = {
    regular: { text: '普通', cls: 'bg-gray-100 text-gray-700' },
    silver: { text: '银牌', cls: 'bg-gray-200 text-gray-800' },
    gold: { text: '金牌', cls: 'bg-yellow-100 text-yellow-800' },
};

export function partnerLevelBadge(level) {
    return PARTNER_LEVEL[level] || { text: level ?? '', cls: 'bg-gray-100 text-gray-700' };
}
