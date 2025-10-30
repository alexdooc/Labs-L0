function formatDate(dateString) {
    const date = new Date(dateString);
    return date.toLocaleString('ru-RU');
}

function formatCurrency(amount, currency) {
    const currencyCode = currency || 'USD';
    
    if (currencyCode === 'RUB' || currencyCode === 'rub') {
        return `${(amount / 100).toFixed(2)} ₽`;
    }
    
    try {
        return new Intl.NumberFormat('ru-RU', {
            style: 'currency',
            currency: currencyCode
        }).format(amount / 100);
    } catch (error) {
        // Fallback для неподдерживаемых валют
        return `${(amount / 100).toFixed(2)} ${currencyCode}`;
    }
}

function showError(message) {
    let errorDiv = document.getElementById('errorMessage');
    if (!errorDiv) {
        errorDiv = document.createElement('div');
        errorDiv.id = 'errorMessage';
        errorDiv.className = 'error-message';
        document.querySelector('.search-section').appendChild(errorDiv);
    }
    errorDiv.textContent = message;
    errorDiv.style.display = 'block';
    hideOrderResult();
    hideLoading();
}

function hideError() {
    const errorDiv = document.getElementById('errorMessage');
    if (errorDiv) {
        errorDiv.style.display = 'none';
    }
}

function showLoading() {
    let loadingDiv = document.getElementById('loading');
    if (!loadingDiv) {
        loadingDiv = document.createElement('div');
        loadingDiv.id = 'loading';
        loadingDiv.className = 'loading';
        loadingDiv.innerHTML = `
            <div class="spinner"></div>
            <p>Загрузка деталей заказа...</p>
        `;
        document.querySelector('.search-section').appendChild(loadingDiv);
    }
    loadingDiv.style.display = 'block';
    hideOrderResult();
    hideError();
}

function hideLoading() {
    const loadingDiv = document.getElementById('loading');
    if (loadingDiv) {
        loadingDiv.style.display = 'none';
    }
}

function showOrderResult() {
    const resultDiv = document.getElementById('orderResult');
    if (resultDiv) {
        resultDiv.style.display = 'block';
    }
}

function hideOrderResult() {
    const resultDiv = document.getElementById('orderResult');
    if (resultDiv) {
        resultDiv.style.display = 'none';
    }
}

function renderOrder(order) {
    if (!order) return '<div class="error-message">Неверные данные заказа</div>';
    
    const currency = order.payment ? order.payment.currency : 'USD';
    
    let itemsHTML = '';
    if (order.items && order.items.length > 0) {
        order.items.forEach(item => {
            itemsHTML += `
                <div class="item-card">
                    <div class="item-header">
                        <span class="item-name">${escapeHtml(item.name)}</span>
                        <span class="item-price">${formatCurrency(item.total_price, currency)}</span>
                    </div>
                    <div class="info-grid">
                        <div class="info-card">
                            <div class="info-row">
                                <span class="info-label">Бренд:</span>
                                <span class="info-value">${escapeHtml(item.brand)}</span>
                            </div>
                            <div class="info-row">
                                <span class="info-label">Размер:</span>
                                <span class="info-value">${escapeHtml(item.size)}</span>
                            </div>
                            <div class="info-row">
                                <span class="info-label">Скидка:</span>
                                <span class="info-value">${item.sale}%</span>
                            </div>
                        </div>
                        <div class="info-card">
                            <div class="info-row">
                                <span class="info-label">Цена:</span>
                                <span class="info-value">${formatCurrency(item.price, currency)}</span>
                            </div>
                            <div class="info-row">
                                <span class="info-label">Статус:</span>
                                <span class="info-value">${item.status}</span>
                            </div>
                            <div class="info-row">
                                <span class="info-label">Chrt ID:</span>
                                <span class="info-value">${item.chrt_id}</span>
                            </div>
                        </div>
                    </div>
                </div>
            `;
        });
    }

    return `
        <div class="order-header">
            <div class="order-id">Заказ: ${escapeHtml(order.order_uid)}</div>
            <div class="order-meta">
                <div class="meta-item">Трек номер: ${escapeHtml(order.track_number)}</div>
                <div class="meta-item">Тип: ${escapeHtml(order.entry)}</div>
                <div class="meta-item">Создан: ${formatDate(order.date_created)}</div>
                <div class="meta-item">Клиент: ${escapeHtml(order.customer_id)}</div>
            </div>
        </div>

        <div class="info-section">
            <h3 class="section-title">Информация о доставке</h3>
            <div class="info-grid">
                <div class="info-card">
                    <div class="info-row">
                        <span class="info-label">Имя:</span>
                        <span class="info-value">${escapeHtml(order.delivery.name)}</span>
                    </div>
                    <div class="info-row">
                        <span class="info-label">Телефон:</span>
                        <span class="info-value">${escapeHtml(order.delivery.phone)}</span>
                    </div>
                    <div class="info-row">
                        <span class="info-label">Email:</span>
                        <span class="info-value">${escapeHtml(order.delivery.email)}</span>
                    </div>
                </div>
                <div class="info-card">
                    <div class="info-row">
                        <span class="info-label">Адрес:</span>
                        <span class="info-value">${escapeHtml(order.delivery.address)}</span>
                    </div>
                    <div class="info-row">
                        <span class="info-label">Город:</span>
                        <span class="info-value">${escapeHtml(order.delivery.city)}</span>
                    </div>
                    <div class="info-row">
                        <span class="info-label">Регион:</span>
                        <span class="info-value">${escapeHtml(order.delivery.region)}</span>
                    </div>
                    <div class="info-row">
                        <span class="info-label">Индекс:</span>
                        <span class="info-value">${escapeHtml(order.delivery.zip)}</span>
                    </div>
                </div>
            </div>
        </div>

        <div class="info-section">
            <h3 class="section-title">Информация об оплате</h3>
            <div class="info-grid">
                <div class="info-card">
                    <div class="info-row">
                        <span class="info-label">Транзакция:</span>
                        <span class="info-value">${escapeHtml(order.payment.transaction)}</span>
                    </div>
                    <div class="info-row">
                        <span class="info-label">Провайдер:</span>
                        <span class="info-value">${escapeHtml(order.payment.provider)}</span>
                    </div>
                    <div class="info-row">
                        <span class="info-label">Валюта:</span>
                        <span class="info-value">${escapeHtml(order.payment.currency)}</span>
                    </div>
                </div>
                <div class="info-card">
                    <div class="info-row">
                        <span class="info-label">Сумма:</span>
                        <span class="info-value">${formatCurrency(order.payment.amount, currency)}</span>
                    </div>
                    <div class="info-row">
                        <span class="info-label">Стоимость доставки:</span>
                        <span class="info-value">${formatCurrency(order.payment.delivery_cost, currency)}</span>
                    </div>
                    <div class="info-row">
                        <span class="info-label">Сумма товаров:</span>
                        <span class="info-value">${formatCurrency(order.payment.goods_total, currency)}</span>
                    </div>
                    <div class="info-row">
                        <span class="info-label">Банк:</span>
                        <span class="info-value">${escapeHtml(order.payment.bank)}</span>
                    </div>
                </div>
            </div>
        </div>

        <div class="info-section">
            <h3 class="section-title">Товары в заказе (${order.items ? order.items.length : 0})</h3>
            <div class="items-grid">
                ${itemsHTML}
            </div>
        </div>

        <div class="info-section">
            <h3 class="section-title">Дополнительная информация</h3>
            <div class="info-grid">
                <div class="info-card">
                    <div class="info-row">
                        <span class="info-label">Локаль:</span>
                        <span class="info-value">${escapeHtml(order.locale)}</span>
                    </div>
                    <div class="info-row">
                        <span class="info-label">Служба доставки:</span>
                        <span class="info-value">${escapeHtml(order.delivery_service)}</span>
                    </div>
                </div>
                <div class="info-card">
                    <div class="info-row">
                        <span class="info-label">Shardkey:</span>
                        <span class="info-value">${escapeHtml(order.shardkey)}</span>
                    </div>
                    <div class="info-row">
                        <span class="info-label">SM ID:</span>
                        <span class="info-value">${order.sm_id}</span>
                    </div>
                </div>
            </div>
        </div>
    `;
}

function escapeHtml(unsafe) {
    if (unsafe === null || unsafe === undefined) return '';
    return unsafe.toString()
        .replace(/&/g, "&amp;")
        .replace(/</g, "&lt;")
        .replace(/>/g, "&gt;")
        .replace(/"/g, "&quot;")
        .replace(/'/g, "&#039;");
}

function fetchOrder() {
    const orderIdInput = document.getElementById('orderId');
    if (!orderIdInput) return;
    
    const orderId = orderIdInput.value.trim();
    
    if (!orderId) {
        showError('Пожалуйста, введите UID заказа');
        return;
    }

    showLoading();
    hideError();

    fetch('/api/order?uid=' + encodeURIComponent(orderId))
        .then(response => {
            if (!response.ok) {
                if (response.status === 404) {
                    throw new Error('Заказ не найден. Пожалуйста, проверьте UID заказа и попробуйте снова.');
                } else if (response.status === 400) {
                    throw new Error('Неверный формат UID заказа.');
                } else {
                    throw new Error('Ошибка сервера: ' + response.status);
                }
            }
            return response.json();
        })
        .then(data => {
            const resultDiv = document.getElementById('orderResult');
            if (resultDiv) {
                resultDiv.innerHTML = renderOrder(data);
                resultDiv.style.display = 'block';
            }
            hideError();
        })
        .catch(error => {
            showError(error.message);
        })
        .finally(() => {
            hideLoading();
        });
}

document.addEventListener('DOMContentLoaded', function() {
    const orderIdInput = document.getElementById('orderId');
    if (orderIdInput) {
        orderIdInput.focus();
        
        orderIdInput.addEventListener('keypress', function(e) {
            if (e.key === 'Enter') {
                fetchOrder();
            }
        });
    }
    
    const searchBtn = document.querySelector('.search-btn');
    if (searchBtn && !searchBtn.onclick) {
        searchBtn.addEventListener('click', fetchOrder);
    }
});