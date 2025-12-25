// cmd/rpc.go
package cmd

import (
	"email-sender/internal/rpc"
	"fmt"
	"net"

	pb "email-sender/api"

	"github.com/spf13/cobra"
	"google.golang.org/grpc"
)

var (
	rpcPort int
)

var rpcCmd = &cobra.Command{
	Use:   "rpc",
	Short: "Start RPC server",
	Long:  `Start the email sender as an RPC service`,
	RunE:  runRPC,
}

func init() {
	rootCmd.AddCommand(rpcCmd)
	rpcCmd.Flags().IntVarP(&rpcPort, "port", "p", 50051, "RPC server port")
}

func runRPC(cmd *cobra.Command, args []string) error {
	// 初始化配置
	initConfig()

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", rpcPort))
	if err != nil {
		return fmt.Errorf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	rpcServer := rpc.NewEmailSenderServer()

	// 注册服务（假设 proto 已生成）
	pb.RegisterEmailSenderServiceServer(grpcServer, rpcServer)

	fmt.Printf("RPC server listening on port %d\n", rpcPort)
	if err := grpcServer.Serve(lis); err != nil {
		return fmt.Errorf("failed to serve: %v", err)
	}

	return nil
}
