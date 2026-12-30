<?php
namespace Illuminate\Http\Concerns;

trait InteractsWithInput
{
    /** @return string|array|null */
    public function query($key = null, $default = null)
    {
    }

    /** @return string|array|null */
    public function header($key = null, $default = null)
    {
    }
}
