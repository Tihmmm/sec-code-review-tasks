package com.example.task4.service.impl;

import com.example.task4.model.response.FileUploadResponse;
import com.example.task4.service.FileService;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.apache.commons.compress.archivers.zip.ZipArchiveEntry;
import org.apache.commons.compress.archivers.zip.ZipFile;
import org.springframework.stereotype.Service;
import org.springframework.web.multipart.MultipartFile;

import java.io.*;
import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.Paths;

import static java.nio.file.StandardCopyOption.REPLACE_EXISTING;

@Slf4j
@Service
@RequiredArgsConstructor
public class FileServiceImpl implements FileService {

    private final String baseDir = "/webfiles/";

    @Override
    public FileUploadResponse upload(MultipartFile file) throws IOException {
        String filepath = baseDir + file.getOriginalFilename();

        try {
            File destFile = new File(filepath);
            InputStream inputStream = file.getInputStream();
            Files.copy(inputStream, destFile.toPath());
        } catch (IOException e) {
            return new FileUploadResponse(filepath, false, e.toString());
        }

        return new FileUploadResponse(filepath, true, "");
    }

    @Override
    public File download(String filename) throws IOException {
        String filepath = baseDir + filename;

        return new File(filepath);
    }

}