<?php
namespace Added;

use Illuminate\Database\Connection;
use Illuminate\Database\Query\Builder;
use Illuminate\Support\Facades\DB;

class Query extends Builder
{
    public function nothing(): int
    {
        return 1;
    }
}

class OwnConnection extends Connection
{
    public function query()
    {
        return new Query;
    }
}

DB::extend('own', fn (array $config): Connection => new OwnConnection);
