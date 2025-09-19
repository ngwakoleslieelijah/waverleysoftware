// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

import "@openzeppelin/contracts/access/Ownable.sol";
import "@openzeppelin/contracts/token/ERC721/ERC721.sol";
import "@openzeppelin/contracts/utils/Counters.sol";

contract CertificateVerification is ERC721, Ownable {
    using Counters for Counters.Counter;
    Counters.Counter private _tokenIds;

    struct Certificate {
        string studentId;
        string certificateHash;
        string metadataURI;
        uint256 issuanceDate;
        bool isValid;
    }

    mapping(uint256 => Certificate) public certificates;
    mapping(string => uint256[]) public studentCertificates;

    event CertificateIssued(
        uint256 indexed tokenId,
        string studentId,
        string certificateHash,
        string metadataURI
    );
    
    event CertificateRevoked(uint256 indexed tokenId);

    constructor() ERC721("SchoolManagementCertificate", "SMC") {}

    function issueCertificate(
        string memory studentId,
        string memory certificateHash,
        string memory metadataURI,
        address studentWallet
    ) public onlyOwner returns (uint256) {
        _tokenIds.increment();
        uint256 newTokenId = _tokenIds.current();

        certificates[newTokenId] = Certificate({
            studentId: studentId,
            certificateHash: certificateHash,
            metadataURI: metadataURI,
            issuanceDate: block.timestamp,
            isValid: true
        });

        studentCertificates[studentId].push(newTokenId);
        _safeMint(studentWallet, newTokenId);

        emit CertificateIssued(newTokenId, studentId, certificateHash, metadataURI);
        return newTokenId;
    }

    function revokeCertificate(uint256 tokenId) public onlyOwner {
        require(certificates[tokenId].isValid, "Certificate is already revoked");
        certificates[tokenId].isValid = false;
        emit CertificateRevoked(tokenId);
    }

    function getStudentCertificates(string memory studentId) 
        public 
        view 
        returns (uint256[] memory) 
    {
        return studentCertificates[studentId];
    }

    function getCertificate(uint256 tokenId)
        public
        view
        returns (
            string memory studentId,
            string memory certificateHash,
            string memory metadataURI,
            uint256 issuanceDate,
            bool isValid
        )
    {
        Certificate memory cert = certificates[tokenId];
        return (
            cert.studentId,
            cert.certificateHash,
            cert.metadataURI,
            cert.issuanceDate,
            cert.isValid
        );
    }

    function tokenURI(uint256 tokenId) 
        public 
        view 
        virtual 
        override 
        returns (string memory) 
    {
        require(_exists(tokenId), "Certificate does not exist");
        return certificates[tokenId].metadataURI;
    }
}