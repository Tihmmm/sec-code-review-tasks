package com.example.task4.exception;

import lombok.AllArgsConstructor;
import lombok.Getter;

@Getter
@AllArgsConstructor
public class PathDisallowedException extends RuntimeException{

    private String filepath;
}
