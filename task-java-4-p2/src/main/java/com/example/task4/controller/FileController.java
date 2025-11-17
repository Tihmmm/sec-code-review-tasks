package com.example.task4.controller;

import com.example.task4.model.response.FileUploadResponse;
import com.example.task4.service.FileService;
import lombok.RequiredArgsConstructor;
import lombok.SneakyThrows;
import org.springframework.core.io.FileSystemResource;
import org.springframework.http.MediaType;
import org.springframework.web.bind.annotation.*;
import org.springframework.web.multipart.MultipartFile;

@RestController
@RequiredArgsConstructor
@RequestMapping(value = "/shared-file")
public class FileController {
    private final FileService fileService;

    @SneakyThrows
    @PostMapping(path = "unarchive")
    public FileUploadResponse unarchiveZip(@RequestParam String filename, String outDir) {
        return fileService.unarchiveZip(filename, outDir);
    }

    @SneakyThrows
    @PostMapping(path = "upload", consumes = MediaType.MULTIPART_FORM_DATA_VALUE)
    public FileUploadResponse upload(@RequestParam("file") MultipartFile file) {
        return fileService.upload(file);
    }

    @SneakyThrows
    @GetMapping
    public FileSystemResource download(@RequestParam String filename) {
        return new FileSystemResource(fileService.download(filename));
    }
}
