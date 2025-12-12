package com.example.task4.model.response;

import lombok.AllArgsConstructor;
import lombok.Getter;

@AllArgsConstructor
@Getter
public class FileUploadResponse {
    String filePath;
    boolean success;
    String error;
}
