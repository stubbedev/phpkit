<?php

namespace Laravel\Octane;

class ApplicationFactory
{
    public function bootstrap($app, array $initialInstances = [])
    {
        foreach ($initialInstances as $key => $value) {
            $app->instance($key, $value);
        }
    }
}
