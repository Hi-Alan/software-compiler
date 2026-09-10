<?php

// Stub — overwritten by overlay on compile.
use Illuminate\Support\Facades\Route;

Route::get('/', function () {
    return response()->json([
        'app' => 'app',
        'status' => 'ok',
    ]);
});
