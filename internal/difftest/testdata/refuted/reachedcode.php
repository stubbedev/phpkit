<?php

use Illuminate\Http\Client\PendingRequest;
use Illuminate\Http\Client\Response;
use Symfony\Component\ErrorHandler\ErrorRenderer\HtmlErrorRenderer;

$sink = fopen('php://memory', 'w+');
$handler = (new ReflectionMethod(PendingRequest::class, 'sinkStubHandler'))->invoke(new PendingRequest(), $sink);
$handler(new Response(new GuzzleHttp\Psr7\Response(200, [], 'body')));

return str_contains((new HtmlErrorRenderer(true))->render(new Exception('shown'))->getAsString(), 'trace-line')
    && fgets($sink) === 'body';
