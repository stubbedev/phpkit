<?php

use Symfony\Component\HttpFoundation\Request;
use Symfony\Component\HttpFoundation\RequestStack;
use Symfony\Component\HttpFoundation\UrlHelper;

foreach (['', '?', '/', '/a', '/a?b=c', '/a?b=c?d', '//', '?b=c'] as $uri) {
    if (!is_string((explode('?', $uri, 2) + [1 => null])[0])) {
        return false;
    }
}

$url = static function (string $uri, string $path): string {
    $stack = new RequestStack();
    $stack->push(Request::create('http://h'.$uri));

    return (new UrlHelper($stack))->getAbsoluteUrl($path);
};

return $url('/a', '#x') === 'http://h/a#x'
    && $url('/a?b=c', '#x') === 'http://h/a?b=c#x'
    && $url('', '?d=e') === 'http://h/?d=e';
