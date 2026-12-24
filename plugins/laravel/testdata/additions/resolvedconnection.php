<?php
namespace Added;

use Illuminate\Database\Connection;
use Illuminate\Database\Query;

Connection::resolverFor('own', fn (): Connection => new class extends Connection {
    public function query()
    {
        return new class extends Query\Builder {
            public function __call($method, $parameters)
            {
                return $this;
            }
        };
    }
});
