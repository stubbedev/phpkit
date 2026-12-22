<?php
namespace App\Builders;

use App\Models\Scoped\Page;
use Illuminate\Database\Eloquent\Builder;

/** @extends Builder<Page> */
class PageBuilder extends Builder
{
    public function visible(): static
    {
        return $this;
    }

    protected function hidden(): int
    {
        return 1;
    }
}
