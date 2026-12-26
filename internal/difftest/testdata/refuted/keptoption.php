<?php

use GuzzleHttp\Client;
use GuzzleHttp\Handler\MockHandler;
use GuzzleHttp\Psr7\Response;

$others = [[], ['json' => ['a' => 1]], ['form_params' => ['a' => 1]], ['multipart' => []], ['headers' => ['X-Own' => 'a']]];

return array_all($others, static function (array $other): bool {
    $handler = new MockHandler([new Response()]);
    (new Client(['handler' => $handler]))->request('POST', 'http://localhost/', $other + ['decode_content' => 'br']);

    return $handler->getLastRequest()->getHeader('Accept-Encoding') === ['br'];
});
