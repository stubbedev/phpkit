<?php

$refused = static function (Closure $call): bool {
    try {
        $call();
    } catch (TypeError) {
        return true;
    }

    return false;
};
$split = false;
for ($i = 0; null !== $part = $split[$i] ?? null; ++$i) {
    return false;
}

return $refused(static fn () => count($split))
    && $refused(static fn () => array_pop($split))
    && $refused(static fn () => strlen([]));
