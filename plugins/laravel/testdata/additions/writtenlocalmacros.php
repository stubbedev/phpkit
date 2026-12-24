<?php
namespace Added;

use Illuminate\Database\Eloquent\Builder;

class LocalBuilder extends Builder
{
    public function add(\Closure $macro): void
    {
        $this->localMacros['nothing'] = $macro;
    }
}
