<?php

$server = stream_socket_server('tcp://127.0.0.1:0');
$read = $except = [];
$write = [$server];
$selected = stream_select($read, $write, $except, 0, 0);

return is_int($selected) && is_array($write) && $read === [] && $except === [];
