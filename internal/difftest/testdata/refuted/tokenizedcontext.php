<?php

set_error_handler(static fn (int $level, string $message): never => throw new \ErrorException($message));
$render = new \ReflectionMethod(\Symfony\Component\ErrorHandler\ErrorRenderer\HtmlErrorRenderer::class, 'formatLogContext');
$renderer = new \Symfony\Component\ErrorHandler\ErrorRenderer\HtmlErrorRenderer();
$values = ['', 'text', '"quoted"', 'back\\slash', '&amp; <b>', 'true 1.5', 0, -12, 1.5, 1e100, true, false, null, [], ['nested' => 'null'], [1, 'two', [3]]];

try {
    foreach ($values as $value) {
        foreach (['key', '', '12', 'null', '"'] as $key) {
            $render->invoke($renderer, [$key => $value]);
        }
    }

    return str_contains($render->invoke($renderer, ['key' => ['text', 12, null]]), 'log-json-num');
} catch (\ErrorException) {
    return false;
} finally {
    restore_error_handler();
}
