<script>
    import {onMount} from "svelte"
    let data = []
    const link = "http://koldin.myddns.me"

    onMount(async () => {
        let res = await fetch(link + "/products")
        res = await res.json()
        if(res.error == true) return 
        data = res.data
    })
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
    {#if data.length < 1}
        <h1 style="font-size:50px; margin: 0 auto;">page not found</h1>
    {:else}
    {#each data as data}
    <!-- svelte-ignore a11y-invalid-attribute -->
    <a href="{data.id}" class="item">
        <div class="itemLogo">
            <img src="{data.image}" alt="product_image">
        </div>
        <div class="itemName">{data.name}</div>
        <div class="priceTag">
            <strong>{data.price}</strong>원
        </div>
    </a>
    {/each}
    {/if}
</div>