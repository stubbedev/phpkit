<?php

declare(strict_types=1);

use GuzzleHttp\Handler\HeaderProcessor;
use GuzzleHttp\Handler\StreamHandler;
use GuzzleHttp\Psr7\Utils;

$headers = ['42' => ['numbered'], 'Transfer-Encoding' => ['chunked']];
$removed = $headers;

$handled = HeaderProcessor::parseTransferEncoding($headers)
    && HeaderProcessor::removeHeader('42', $removed) === ['numbered']
    && (new ReflectionMethod(StreamHandler::class, 'removeChunkedTransferCoding'))->invoke(null, $headers) === ['42' => ['numbered']];

try {
    Utils::caselessEquals(array_key_first($headers), 'Transfer-Encoding');
} catch (TypeError) {
    return $handled;
}

return false;
