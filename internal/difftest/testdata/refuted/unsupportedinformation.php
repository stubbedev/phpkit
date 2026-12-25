<?php

namespace Symfony\Component\HttpFoundation;

$asked = 0;

function headers_sent(): bool
{
    global $asked;
    ++$asked;

    return false;
}

$response = new Response();
$response->headers->set('Link', '</style.css>; rel=preload');
$response->sendHeaders(103);

return \function_exists('headers_send')
    || $asked === 1 && !(new \ReflectionProperty(Response::class, 'sentHeaders'))->isInitialized($response);
