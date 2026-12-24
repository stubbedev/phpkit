<?php

namespace App\InferredHolders;

final class Job
{
    public ?int $backoff = null;

    public mixed $payload = null;

    public ?Job $next = null;
}

/** @param \Closure(Job): mixed $made */
function made(\Closure $made): mixed
{
    return $made(new Job());
}

function assigned(mixed $listener): void
{
    made(function ($job) use ($listener) {
        $job->backoff = $listener;
        $job->payload = $listener;

        return $job;
    });
    made(function (Job $job) use ($listener) {
        $job->backoff = $listener;
        $job->payload = $listener;

        return $job;
    });
    made(function ($job) use ($listener) {
        if ($job->next !== null) {
            $job->next->backoff = $listener;
        }

        return $job;
    });
    made(function ($job) use ($listener) {
        if (is_int($listener)) {
            $job->backoff = $listener;
        }

        return $job;
    });
    made(function ($job) {
        $job->backoff = 1;

        return $job;
    });
}
