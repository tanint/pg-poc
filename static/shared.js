// Shared navigation and state management for all pages

async function loadState() {
    try {
        const resp = await fetch('/api/state');
        return await resp.json();
    } catch {
        return { customer_id: '', charges: [] };
    }
}

function renderNav(currentPage) {
    loadState().then(state => {
        const hasCustomer = !!state.customer_id;
        const hasCIT = state.charges?.some(c => c.type === 'CIT' && c.status === 'successful');
        const hasMIT = state.charges?.some(c => c.type === 'MIT' && c.status === 'successful');
        const hasCharges = state.charges?.length > 0;

        const pages = [
            { id: 'checkout', path: '/', label: 'Checkout', step: 1, enabled: true, done: hasCIT },
            { id: 'cards', path: '/cards', label: 'Cards', step: 2, enabled: hasCustomer, done: hasCustomer },
            { id: 'mit', path: '/mit', label: 'MIT', step: 3, enabled: hasCIT, done: hasMIT },
            { id: 'refund', path: '/refund', label: 'Refund', step: 4, enabled: hasCharges, done: false },
            { id: 'webhooks', path: '/webhooks', label: 'Webhooks', step: 5, enabled: true, done: false },
            { id: 'customers', path: '/customers', label: 'Customers', step: 6, enabled: hasCustomer, done: false },
        ];

        let navHTML = '';
        for (const page of pages) {
            let classes = '';
            if (page.id === currentPage) classes += ' active';
            if (page.done && page.id !== currentPage) classes += ' done';
            if (!page.enabled) classes += ' disabled';

            navHTML += `<a href="${page.path}" class="${classes}">`;
            navHTML += `<span class="step-num">${page.done && page.id !== currentPage ? '✓' : page.step}</span>`;
            navHTML += `${page.label}</a>`;
        }

        document.getElementById('nav').innerHTML = navHTML;

        // Render state bar
        renderStateBar(state);
    });
}

function renderStateBar(state) {
    const bar = document.getElementById('state-bar');
    if (!bar) return;

    const hasCustomer = !!state.customer_id;
    const cardCount = hasCustomer ? '...' : '0';
    const chargeCount = state.charges?.length || 0;
    const citCount = state.charges?.filter(c => c.type === 'CIT' && c.status === 'successful').length || 0;
    const mitCount = state.charges?.filter(c => c.type === 'MIT').length || 0;

    bar.innerHTML = `
        <div class="item">
            <span class="dot ${hasCustomer ? 'green' : 'gray'}"></span>
            Customer: ${hasCustomer ? '<code>' + state.customer_id.slice(0, 20) + '...</code>' : 'none'}
        </div>
        <div class="item">
            <span class="dot ${citCount > 0 ? 'green' : 'gray'}"></span>
            CIT: ${citCount}
        </div>
        <div class="item">
            <span class="dot ${mitCount > 0 ? 'green' : 'gray'}"></span>
            MIT: ${mitCount}
        </div>
        <div class="item">
            Charges: ${chargeCount}
        </div>
    `;

    // Load card count async if customer exists
    if (hasCustomer) {
        fetch('/api/cards').then(r => r.json()).then(data => {
            if (data.cards) {
                const cardEl = bar.querySelector('.item:first-child');
                if (cardEl) {
                    cardEl.innerHTML += ` (${data.cards.length} cards)`;
                }
            }
        }).catch(() => {});
    }
}
