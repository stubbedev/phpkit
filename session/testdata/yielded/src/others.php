<?php
namespace Followed;

function others(Rows $rows): int { return takes(...$rows->others(), ...[1, 2]); }
