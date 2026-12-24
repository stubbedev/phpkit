<?php

final class CountsQueuedRuns implements \Illuminate\Contracts\Queue\ShouldQueue
{
    public static int $runs = 0;

    public function handle(): void
    {
        self::$runs++;
    }
}

$withoutQueue = new \Illuminate\Bus\Dispatcher(new \Illuminate\Container\Container(), null);
$withoutQueue->bulk([new CountsQueuedRuns(), new CountsQueuedRuns()]);

return CountsQueuedRuns::$runs === 2;
