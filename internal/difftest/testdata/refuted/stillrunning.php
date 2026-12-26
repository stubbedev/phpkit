<?php

use GuzzleHttp\Handler\CurlMultiHandler;

$handler = new CurlMultiHandler();
$active = new ReflectionProperty($handler, 'active');
$execute = new ReflectionMethod($handler, 'executeMulti');
$idle = $execute->invoke($handler) === CURLM_OK && $active->getValue($handler) === 0;

$transfer = curl_init('http://127.0.0.1:1/');
curl_multi_add_handle((new ReflectionMethod($handler, 'getMultiHandle'))->invoke($handler), $transfer);
$busy = $execute->invoke($handler) === CURLM_OK && $active->getValue($handler) === 1;

return $idle && $busy && (string) $active->getType() === 'int';
