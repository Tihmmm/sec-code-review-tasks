package com.example.task4.commons.handler;

import com.example.task4.exception.PathDisallowedException;
import com.example.task4.model.response.FileUploadResponse;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.RestControllerAdvice;

import java.io.FileNotFoundException;
import java.nio.file.NoSuchFileException;

@RestControllerAdvice
public class PathExceptionHandler {

    @ExceptionHandler(value = PathDisallowedException.class)
    public FileUploadResponse handlePathDisallowedException(PathDisallowedException ex) {

        return new FileUploadResponse(ex.getFilepath(), false, ex.getMessage());
    }

    @ExceptionHandler(value = NoSuchFileException.class)
    public FileUploadResponse handleFileNoSuchFileException(NoSuchFileException ex) {

        return new FileUploadResponse("", false, ex.getMessage());
    }

    @ExceptionHandler(value = FileNotFoundException.class)
    public FileUploadResponse handleFileNotFoundException(FileNotFoundException ex) {

        return new FileUploadResponse("", false, ex.getMessage());
    }

}
