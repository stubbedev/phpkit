<?php

namespace Illuminate\Foundation\Bootstrap;

class HandleExceptions
{
    protected function ensureNullLogDriverIsConfigured()
    {
        $config = $this->app['config'];
        $config->set('logging.channels.null', ['driver' => 'monolog']);
    }
}
