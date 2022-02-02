<script>
</script>

<style>
/* ===== main items ===== */
#container {
    display: flex;
    flex-wrap: wrap;
    width: 120rem;
    margin: 0 auto;
}

.item {
    margin-top: 0.5rem;
    width: 23rem;
    height: 28.5rem;
    display: flex;
    flex-direction: column;
    border: 0.1rem solid transparent;
    padding: 0.5rem;
    margin: 2.9rem;
}
.item > * {
    direction: ltr;
    font-size: 1.6rem;
}
.item:hover {
    box-shadow: 0 0.5rem 2.5rem rgba(168, 168, 168, 0.486);
}

.itemLogo > img {
    width: 23rem;
    height: 23rem;
}

.priceTag {
    padding-top: 0.5rem;
    color: rgb(187, 0, 0);
    font-size: 1.6rem;
}
.priceTag > strong { font-size: 1.6rem; }
/* ===== main items ===== */
</style>

<div id="container">
    <!-- svelte-ignore a11y-invalid-attribute -->
    <a href="" class="item">
        <div class="itemLogo">
            <img src="https://thumbnail8.coupangcdn.com/thumbnails/remote/230x230ex/image/rs_quotation_api/aighddvu/a7511b08af304bc6bc4055c3c90f124c.jpg" alt="product_image">
        </div>
        <div class="itemName">hello World</div>
        <div class="priceTag">
            <strong>1,234</strong>원
        </div>
    </a>
</div>