<?php

$running = static function (mixed $given, CurlHandle ...$handles): mixed {
    $multi = curl_multi_init();
    foreach ($handles as $handle) {
        curl_multi_add_handle($multi, $handle);
    }
    curl_multi_exec($multi, $given);

    return $given;
};
$typed = new class {
    public int $active = 0;
};
curl_multi_exec(curl_multi_init(), $typed->active);

return array_all([null, false, 1.5, 'text', '7', 9], static fn (mixed $given): bool => $running($given) === 0
        && $running($given, curl_init('http://127.0.0.1:1/')) === 1)
    && $typed->active === 0;
