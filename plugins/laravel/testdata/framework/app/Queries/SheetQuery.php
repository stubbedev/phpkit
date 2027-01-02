<?php

namespace App\Queries;

use Illuminate\Database\Eloquent\Builder;

class SheetQuery extends Builder
{
    public function open(): self
    {
        return $this->where('open', true);
    }

    /** @return $this */
    public function joined(): static
    {
        return $this->join('owners', 'owners.id', '=', 'sheets.owner_id');
    }
}
