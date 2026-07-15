document.addEventListener('DOMContentLoaded', () => {
    const searchBtn = document.getElementById('searchBtn');
    const searchInput = document.getElementById('searchInput');
    const resultsSection = document.getElementById('resultsSection');
    
    // Modal Elements
    const modal = document.getElementById('productModal');
    const closeBtn = document.querySelector('.close-btn');
    const modalProductName = document.getElementById('modalProductName');
    const modalProductPrice = document.getElementById('modalProductPrice');
    const modalProductDesc = document.getElementById('modalProductDesc');
    const reviewsList = document.getElementById('reviewsList');
    const aiSummarizeBtn = document.getElementById('aiSummarizeBtn');
    const aiSummaryText = document.getElementById('aiSummaryText');
    const addToCartBtn = document.getElementById('addToCartBtn');
    const buyNowBtn = document.getElementById('buyNowBtn');
    const cartBadge = document.getElementById('cartBadge');
    
    let currentProductId = null;
    let currentProductData = null;

    updateCartBadge();

    searchBtn.addEventListener('click', performSearch);
    searchInput.addEventListener('keypress', (e) => {
        if (e.key === 'Enter') performSearch();
    });

    closeBtn.addEventListener('click', () => {
        modal.classList.add('hidden');
    });

    addToCartBtn.addEventListener('click', () => {
        if (!currentProductData) return;
        addToCart(currentProductData);
        alert(`${currentProductData.name} ditambahkan ke keranjang!`);
    });

    buyNowBtn.addEventListener('click', () => {
        if (!currentProductData) return;
        addToCart(currentProductData);
        window.location.href = 'checkout.html';
    });

    function addToCart(product) {
        let cart = JSON.parse(localStorage.getItem('mutiarashop_cart')) || [];
        // Check if exists
        const existing = cart.find(i => i.id === product.id);
        if (existing) {
            existing.qty += 1;
        } else {
            cart.push({ ...product, qty: 1 });
        }
        localStorage.setItem('mutiarashop_cart', JSON.stringify(cart));
        updateCartBadge();
    }

    function updateCartBadge() {
        if(!cartBadge) return;
        let cart = JSON.parse(localStorage.getItem('mutiarashop_cart')) || [];
        const total = cart.reduce((sum, item) => sum + item.qty, 0);
        cartBadge.textContent = total;
    }

    aiSummarizeBtn.addEventListener('click', async () => {
        if (!currentProductId) return;
        aiSummarizeBtn.textContent = '✨ Summarizing...';
        aiSummarizeBtn.disabled = true;
        
        try {
            const res = await fetch(`/api/reviews/summary?product_id=${currentProductId}`);
            const data = await res.json();
            aiSummaryText.textContent = data.summary || "No summary available.";
            aiSummaryText.classList.remove('hidden');
        } catch (e) {
            aiSummaryText.textContent = "Error generating summary.";
            aiSummaryText.classList.remove('hidden');
        } finally {
            aiSummarizeBtn.textContent = '✨ Ringkasan Cerdas (AI)';
            aiSummarizeBtn.disabled = false;
        }
    });

    async function performSearch() {
        const query = searchInput.value;
        if (!query) {
            // Fetch all products from API
            loadProducts();
            return;
        }
        
        try {
            const res = await fetch(`/api/search?q=${encodeURIComponent(query)}`);
            const products = await res.json();
            renderProducts(products);
        } catch (e) {
            console.error("Search failed", e);
            resultsSection.innerHTML = '<p>Error loading products.</p>';
        }
    }

    function renderProducts(products) {
        resultsSection.innerHTML = '';
        if (!products || products.length === 0) {
            resultsSection.innerHTML = '<p>No products found.</p>';
        } else {
            products.forEach(p => {
                const card = document.createElement('div');
                card.className = 'product-card';
                card.innerHTML = `
                    <h3>${p.name}</h3>
                    <p style="color: #94a3b8; font-size: 0.9rem;">Stock: ${p.stock || 10}</p>
                    <span class="price-tag">$${p.price.toFixed(2)}</span>
                `;
                card.addEventListener('click', () => openProductDetails(p.id));
                resultsSection.appendChild(card);
            });
        }
        resultsSection.classList.remove('hidden');
    }

    async function openProductDetails(id) {
        currentProductId = id;
        aiSummaryText.classList.add('hidden');
        reviewsList.innerHTML = 'Loading...';
        
        try {
            // Fetch product detail (Hits MySQL + Redis)
            const prodRes = await fetch(`/api/products/${id}`);
            const product = await prodRes.json();
            currentProductData = product;
            
            modalProductName.textContent = product.name;
            modalProductPrice.textContent = `$${product.price.toFixed(2)}`;
            modalProductDesc.textContent = product.description || "No description available.";
            
            // Fetch reviews (Hits MongoDB)
            const reviewRes = await fetch(`/api/reviews?product_id=${id}`);
            const reviews = await reviewRes.json();
            
            renderReviews(reviews);
            modal.classList.remove('hidden');
        } catch (e) {
            console.error(e);
            alert("Error loading product details");
        }
    }

    function renderReviews(reviews) {
        reviewsList.innerHTML = '';
        if (!reviews || reviews.length === 0) {
            reviewsList.innerHTML = '<p>No reviews yet.</p>';
            return;
        }
        
        reviews.forEach(r => {
            const el = document.createElement('div');
            el.className = 'review-item';
            el.innerHTML = `
                <div><strong>${r.user}</strong> <span style="color:#fbbf24;">${'★'.repeat(r.rating)}</span></div>
                <p style="margin-top:0.5rem; color:#cbd5e1;">${r.comment}</p>
            `;
            reviewsList.appendChild(el);
        });
    }

    // Fetch products from backend API (reflects real stock)
    async function loadProducts() {
        try {
            const res = await fetch('/api/products');
            const products = await res.json();
            if (products && products.length > 0) {
                renderProducts(products);
            } else {
                renderProducts([]);
            }
        } catch (e) {
            console.error("Failed to load products from API", e);
            renderProducts([]);
        }
    }
    
    loadProducts();
});
