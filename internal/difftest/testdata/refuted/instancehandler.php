<?php

$handler = new ReflectionMethod(\Illuminate\Http\Client\PendingRequest::class, 'setHandler');

return !$handler->isStatic();
