$(() => {
    const $content = $(".sl_content");
    const $cards = () => $(".card_i");

    $cards().first().addClass("run");

    let busy = false;
    $(".sld_trigger").on("click", () => {
        if (busy || $cards().length === 0) return;
        busy = true;
        $cards().removeClass("run active");
        setTimeout(() => {
            $content.append($cards().first());
            $cards().first().addClass("active");
            busy = false;
        }, 800);
    });
});