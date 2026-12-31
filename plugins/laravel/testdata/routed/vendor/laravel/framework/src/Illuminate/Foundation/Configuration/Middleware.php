<?php

namespace Illuminate\Foundation\Configuration;

class Middleware
{
    public function getMiddlewareGroups()
    {
        $middleware = [
            'web' => array_values(['auth.session']),
            'api' => [],
        ];

        return $middleware;
    }

    protected function defaultAliases()
    {
        $aliases = [
            'auth' => 'Authenticate',
            'can' => 'Authorize',
            'throttle' => 'ThrottleRequests',
        ];

        if (class_exists('Spark')) {
            $aliases['subscribed'] = 'Subscribed';
        }

        return $aliases;
    }
}
