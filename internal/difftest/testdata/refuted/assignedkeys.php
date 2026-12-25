<?php

use GuzzleHttp\UriTemplate\UriTemplate;
use Illuminate\Bus\Dispatcher;
use Illuminate\Container\Container;
use Illuminate\Contracts\Queue\ShouldQueue;
use Symfony\Component\HttpFoundation\Request;

$bulk = [];
$queue = new class($bulk) {
    public function __construct(private array &$bulk)
    {
    }

    public function bulk($jobs, $data = '', $queue = null)
    {
        $this->bulk[] = count($jobs);
    }
};
$job = static fn (?string $connection) => new class($connection) implements ShouldQueue {
    public function __construct(public ?string $connection)
    {
    }
};
(new Dispatcher(new Container(), static fn () => $queue))->bulk([$job(null), $job('b'), $job('b')]);

return $bulk === [1, 2]
    && Request::create('http://a')->server->get('REQUEST_URI') === '/'
    && Request::create('http://a?b=1')->server->get('REQUEST_URI') === '/?b=1'
    && Request::create('http://a/c')->server->get('REQUEST_URI') === '/c'
    && UriTemplate::expand('{?keys*}', ['keys' => ['a' => ['b' => '1']]]) === '?a%5Bb%5D=1';
