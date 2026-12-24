<?php

$called = static function (array $options): bool {
    if (!is_callable($options['progress'] ?? null)) {
        return false;
    }

    return array_key_exists('progress', $options) && $options['progress']() === 1;
};

return !$called([]) && !$called(['progress' => null]) && $called(['progress' => static fn (): int => 1]);
