<script>
    import {onMount} from "svelte"
    let fillterOpen = false
    const link = "https://koldin.myddns.me"

    onMount(async () => {
        const res = await fetech(link + "/1")
    })
</script>

<style>
/* ===== header ===== */
header {
    margin-top: 3rem;
    margin-bottom: 3rem;
}

#wrap {
    margin: 0 auto;
    display: flex;
    width: 120rem;
    justify-content: space-between;
}
#wrap > * { margin: auto 0; } /* header height set */

/* ===== logo ===== */
#logo > img {
    width: 6rem;
    height: 6rem;
    border-radius: 50%;
}
/* ===== logo ===== */

/* ===== 검색창 ===== */
/* === 검색 영역 === */
#box_header_search { display: flex; }

#searchArea {
    height: 2rem;
    padding: 1.5rem;
    border: 0.2rem solid rgb(212, 1, 1);
    border-radius: 5rem;
    display: flex;
}

    /* === fillter button === */
    #fillterBtn {
        background-color: transparent;
        border: 0.2rem solid rgb(212, 1, 1);
        border-radius: 0.5rem;
        font-size: large;
        padding-left: 3rem;
        padding-right: 3rem;
        margin-left: 2rem;
        cursor: pointer;
    }
    /* === fillter button === */
/* === 검색 영역 === */

/* === input창 === */
#search {
    border: 0;
    width: 50rem;
    height: 2rem;
    background-color: transparent;
    font-size: 2.5rem;
    outline: none;
}
/* === input창 === */

/* === 검색버튼 === */
#submitBtn {
    height: 2rem;
    border: 0;
    background-color: transparent;
    cursor: pointer;
}
#submitBtn > i {
    font-size: 2rem;
    transform: translateY(-0.25rem)
}
/* === 검색버튼 === */
/* ===== 검색창 ===== */

/* === other btns === */
.headerNav > a { padding: 1rem; }
.headerNav > a > i { font-size: 3.5rem; }
/* === other btns === */

/* =====header===== */

/* ===== fillter ===== */
#fillterArea {
    position: absolute;
    top: 0;
    display: flex;
    flex-direction: column;
    width: 100%;
    height: 100%;
}

#fillterMain {
    position: absolute;
    top: 50%;
    left: 50%;
    transform: translate(-50%, -50%);
    width: 100rem;
    height: 70rem;
    border-radius: 1rem;
    background-color: white;
} 

#fillterMain > p { 
    font-size: 1.6rem;
    text-align: center;
}
#fillterMain > div > * { font-size: 1.6rem; }

#fillterBG {
    position: absolute;
    top: 0px;
    width: 100%;
    height: 100%;
    background-color: rgba(117, 117, 117, 0.486);
}
/* ===== fillter ===== */
</style>

<link rel="stylesheet" href="https://use.fontawesome.com/releases/v5.15.4/css/all.css"
        integrity="sha384-DyZ88mC6Up2uqS4h/KRgHuoeGwBcD4Ng9SiP4dIRy0EXTlnuz47vAwmeGwVChigm"
        crossorigin="anonymous">
<header>
    <div id="wrap">
        <div id="logo">
            <img src="https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcQ5VOIJTKhQNgBLepC2ZrFqrEJ4s8fKh0FySbaKu-kQk9IHaRPOo8h6nQ6oglSQX4GxciM&usqp=CAU" alt="logo">
        </div>
        
        <div id="box_header_search">
            <label id="searchArea" for="search">
                <input type="text" id="search" spellcheck="false" autocorrect="off" autocomplete="off" autocapitalize="off">
                <a id="submitBtn">
                    <i class="fas fa-search"></i> <!-- search icon font -->
                </a>
            </label>
            <input type="button" value="필터" on:click="{() => fillterOpen = true}" id="fillterBtn">
        </div>

        <div class="headerNav">
            <!-- svelte-ignore a11y-invalid-attribute -->
            <a href="">
                <i class="fas fa-shopping-cart"></i>
            </a>
            <!-- svelte-ignore a11y-invalid-attribute -->
            <a href="">
                <i class="fas fa-user"></i>
            </a>
        </div>
    </div>
</header>

{#if fillterOpen}
<div id="fillterArea">
    <div id="fillterBG" on:click="{() => fillterOpen = false}"></div>
    <div id="fillterMain">
        <p>많이 들어갈까 했지만 많이 넣으면 더미값 넣을떄 귀찮아 질 것 같아서 적당히 세개...</p>
        <br>
        <div>
            <label for="somthing">somthing</label>
            <input type="checkbox" id="somthing">
        </div>
        <div>
            <label for="somthing">somthing</label>
            <input type="checkbox" id="somthing">
        </div>
        <div>
            <label for="somthing">somthing</label>
            <input type="checkbox" id="somthing">
        </div>
    </div>
</div>
{/if}