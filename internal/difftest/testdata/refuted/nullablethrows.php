<?php

use Illuminate\Http\Client\PendingRequest;

$request = new PendingRequest();
$callback = new ReflectionProperty(PendingRequest::class, 'throwCallback');
$condition = new ReflectionProperty(PendingRequest::class, 'throwIfCallback');
if ($callback->getValue($request) !== null || $condition->getValue($request) !== null) {
    return false;
}
$request->throw();

return $callback->getValue($request) instanceof Closure && $condition->getValue($request) === null;
