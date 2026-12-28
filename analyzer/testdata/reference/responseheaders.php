<?php

namespace Responseheaders;

function fetched(string $url): void
{
    file_get_contents($url);
    var_dump($http_response_header);
}

function opened(string $url): void
{
    if (fopen($url, 'r') !== false && isset($http_response_header)) {
        var_dump($http_response_header);
    }
}

function none(string $url): void
{
    var_dump(strlen($url), $http_response_header);
}
