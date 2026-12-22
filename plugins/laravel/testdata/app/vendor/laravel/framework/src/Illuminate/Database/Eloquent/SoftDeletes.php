<?php
namespace Illuminate\Database\Eloquent;

trait SoftDeletes
{
    /** @return string */
    public function getDeletedAtColumn()
    {
        return defined(static::class.'::DELETED_AT') ? static::DELETED_AT : 'deleted_at';
    }
}
