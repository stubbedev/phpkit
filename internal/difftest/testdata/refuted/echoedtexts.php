<?php

use Symfony\Component\ErrorHandler\ErrorRenderer\HtmlErrorRenderer;

ini_set('zend.exception_ignore_args', '0');
foreach (['escape', 'formatArgs', 'formatArgsAsText'] as $name) {
    $method = new \ReflectionMethod(HtmlErrorRenderer::class, $name);
    if (!$method->isPrivate() || (string) $method->getReturnType() !== 'string') {
        return false;
    }
}

$thrown = static fn(mixed ...$arguments): \Exception => new \RuntimeException('told', 0, new \LogicException());
foreach ([null, 'nonce', static fn(): string => 'made', static fn(): null => null] as $nonce) {
    $renderer = new HtmlErrorRenderer(true);
    $renderer->setNonce($nonce);
    $page = $renderer->render($thrown(['a' => [1, [2, new \stdClass()]], null], 1.5, true, STDIN))->getAsString();
    if (!str_contains($page, 'RuntimeException:') || !str_contains($page, 'array(') || ($nonce === 'nonce') !== str_contains($page, '<script nonce="nonce">')) {
        return false;
    }
}

return true;
