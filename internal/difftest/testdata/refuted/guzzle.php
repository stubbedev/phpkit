<?php

$base = new \GuzzleHttp\Psr7\Uri('http://a/b/c');
$target = new \GuzzleHttp\Psr7\Uri('http://a/b/');

return (string) \GuzzleHttp\Psr7\UriResolver::relativize($base, $target) === './';
