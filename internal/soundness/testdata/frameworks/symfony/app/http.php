<?php

namespace App;

use Symfony\Component\HttpFoundation\Request;

function requests(string $value, int $number): void
{
    $request = Request::create('/x?page=2&flag=1&name=' . rawurlencode($value), 'POST', ['posted' => $value], ['c' => 'd'], [], ['HTTP_X_KIND' => 'k'], 'body');
    $content = $request->getContent();
    $text = $request->getContent(false);
    $stream = $request->getContent(true);
    $page = $request->query->get('page');
    $pageOr = $request->query->get('page', '1');
    $missing = $request->query->get('missing');
    $missingOr = $request->query->get('missing', $number);
    $posted = $request->request->get('posted', '');
    $cookie = $request->cookies->get('c');
    $kind = $request->headers->get('x-kind');
    $kindOr = $request->headers->get('x-other', $value);
    $int = $request->query->getInt('page');
    $string = $request->query->getString('name');
    $flag = $request->query->getBoolean('flag');
    $alnum = $request->query->getAlnum('name');
    $method = $request->getMethod();
    $all = $request->query->all();
    $attribute = $request->attributes->get('none');
    $format = $request->getRequestFormat();
    $ip = $request->getClientIp();
    $uri = $request->getRequestUri();
}
