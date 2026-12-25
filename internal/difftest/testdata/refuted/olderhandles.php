<?php

$guarded = static function (string $class, string $method): bool {
    $reflected = new ReflectionMethod($class, $method);
    $lines = file($reflected->getFileName());
    $body = implode('', array_slice($lines, $reflected->getStartLine() - 1, $reflected->getEndLine() - $reflected->getStartLine() + 1));
    $closes = preg_match_all('/\bcurl_(?:share_)?close\(/', $body);
    $guards = preg_match_all(
        '/\bif \((\\\\?PHP_VERSION_ID < 80000) && \\\\is_resource\(\$handle\)\) \{\s*\\\\?curl_(?:share_)?close\(\$handle\);\s*\}/',
        $body,
        $conditions,
    );

    return $closes === 1 && $guards === 1 && eval("return {$conditions[1][0]};") === false;
};

$share = GuzzleHttp\Handler\CurlShareHandleState::class;
$stream = fopen('php://memory', 'r');
(new ReflectionMethod($share, 'closeHandlerShareHandleOnPhp7'))->invoke(null, $stream);

return is_resource($stream)
    && $guarded($share, 'closeHandlerShareHandleOnPhp7')
    && $guarded(GuzzleHttp\Handler\CurlFactory::class, 'create')
    && $guarded(GuzzleHttp\Handler\CurlFactory::class, 'discardHandle')
    && $guarded(GuzzleHttp\Handler\CurlMultiHandler::class, 'disposeEasyHandle');
