<?php

class Failure extends \RuntimeException
{
    public function request(): string
    {
        return 'request';
    }
}

function failed(\Closure $send): string
{
    try {
        $send();
    } catch (Failure $e) {
        if ($e instanceof \Countable) {
            return 'counted';
        } elseif (method_exists($e, 'request')) {
            return $e->request();
        }

        throw $e;
    }

    return '';
}
