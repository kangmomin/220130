<script>
	import Router from 'svelte-spa-router'
	import Header from "./component/header.svelte"
	import Search from "./component/search.svelte"
	import Product from "./component/eachProduct.svelte"
	
	const routes = {
		"/": Search,
		"/search": Search,
		"/product": Product
	}
</script>

<Header></Header>
<Router {routes}></Router>

<style>
</style>