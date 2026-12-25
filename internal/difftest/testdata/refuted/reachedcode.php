<?php

use Illuminate\Events\CallQueuedListener;
use Illuminate\Http\Client\PendingRequest;
use Illuminate\Http\Client\Response;
use Illuminate\Support\Testing\Fakes\NotificationFake;
use Symfony\Component\ErrorHandler\ErrorRenderer\HtmlErrorRenderer;

use function Symfony\Component\String\u;

$listener = new CallQueuedListener('class', 'method', serialize([1]));
(new ReflectionMethod(CallQueuedListener::class, 'prepareData'))->invoke($listener);

$sink = fopen('php://memory', 'w+');
$handler = (new ReflectionMethod(PendingRequest::class, 'sinkStubHandler'))->invoke(new PendingRequest(), $sink);
$handler(new Response(new GuzzleHttp\Psr7\Response(200, [], 'body')));

$notifications = new class() extends NotificationFake {
    public ?int $times = null;

    public function assertSentToTimes($notifiable, $notification, $times = 1)
    {
        $this->times = $times;
    }
};
$notifications->assertSentTo(new stdClass(), 'notification', 2);

return $notifications->times === 2
    && str_contains((new HtmlErrorRenderer(true))->render(new Exception('shown'))->getAsString(), 'trace-line')
    && $listener->data === [1]
    && fgets($sink) === 'body'
    && u('ab')->ignoreCase()->trimPrefix('A')->toString() === 'b'
    && u('ab')->ignoreCase()->trimSuffix(['B'])->toString() === 'a';
