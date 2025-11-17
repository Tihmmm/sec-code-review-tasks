package com.example.task4.service;

import com.example.task4.model.response.FileUploadResponse;
import org.springframework.web.multipart.MultipartFile;

import java.io.File;
import java.io.IOException;

public interface FileService {

//    FileUploadResponse unarchiveZip(String filename, String outDir) throws IOException;

    FileUploadResponse upload(MultipartFile file) throws IOException;

    File download(String filename) throws IOException;
}
